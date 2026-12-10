/* Framebuffer and TrueType drawing adapted from q2-customizer (NOTICE-customizer.txt). */
#define _GNU_SOURCE
#include <ctype.h>
#include <dirent.h>
#include <errno.h>
#include <fcntl.h>
#include <linux/fb.h>
#include <math.h>
#include <poll.h>
#include <signal.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/ioctl.h>
#include <sys/mman.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/un.h>
#include <time.h>
#include <sys/wait.h>
#include "catalog.h"
#include <unistd.h>
#define STB_TRUETYPE_IMPLEMENTATION
#include "stb_truetype.h"
#define STBI_ONLY_PNG
#define STBI_ONLY_JPEG
#define STBI_ONLY_GIF
#define STBI_MAX_DIMENSIONS 4096
#define STB_IMAGE_IMPLEMENTATION
#include "stb_image.h"
#include "boot.h"
#include "wallpaper.h"
#define LOGICAL_W 375
#define LOGICAL_H 320
#define PANEL_W 320
#define PANEL_H 375
#define THEME_FILE_SD "/mnt/mmc/Q2Pod/theme.txt"
#define THEME_FILE_DATA "/mnt/data/q2pod-theme"
#define FONT_PATH "/release/assets/default/raw/fonts/default.ttf"
#define PACKS "/mnt/mmc/lockscreenimage/packs"
#define INPUT "/tmp/q2-toolbox.input.sock"
/* --- Theme color palette (reads Q2Pod/theme.txt automatically) --- */
typedef struct {
    uint32_t bg, card, card_sel, divider, text, muted, accent, sel_text;
    int is_light;
} palette_t;

static uint32_t rgb_mix(uint32_t a, uint32_t b, int num, int den) {
    int ar = (a >> 16) & 255, ag = (a >> 8) & 255, ab = a & 255;
    int br = (b >> 16) & 255, bg = (b >> 8) & 255, bb = b & 255;
    int r = (ar * (den - num) + br * num) / den;
    int g = (ag * (den - num) + bg * num) / den;
    int bl = (ab * (den - num) + bb * num) / den;
    return 0xFF000000u | ((uint32_t)r << 16) | ((uint32_t)g << 8) | (uint32_t)bl;
}

static int parse_hex6(const char *s, uint32_t *out) {
    uint32_t v = 0;
    for (int i = 0; i < 6; i++) {
        char c = s[i];
        int d = (c >= '0' && c <= '9') ? c - '0'
              : (c >= 'a' && c <= 'f') ? c - 'a' + 10
              : (c >= 'A' && c <= 'F') ? c - 'A' + 10 : -1;
        if (d < 0) return 0;
        v = (v << 4) | (uint32_t)d;
    }
    *out = 0xFF000000u | v;
    return 1;
}

static void load_palette(palette_t *pal) {
    uint32_t bg = 0xFF0E0E10u, accent = 0xFFD9D9DFu;
    int has_accent = 0;

    FILE *f = fopen(THEME_FILE_SD, "r");
    if (!f) f = fopen(THEME_FILE_DATA, "r");
    if (f) {
        char line[256];
        while (fgets(line, sizeof(line), f)) {
            if (strncmp(line, "color bg #", 10) == 0) {
                parse_hex6(line + 10, &bg);
            } else if (strncmp(line, "accent #", 8) == 0) {
                if (parse_hex6(line + 8, &accent)) has_accent = 1;
            }
        }
        fclose(f);
    }

    int lum = (int)(((bg >> 16 & 255) * 299 + (bg >> 8 & 255) * 587 + (bg & 255) * 114) / 1000);
    pal->is_light = (lum >= 128);
    pal->bg = bg;
    pal->accent = accent;
    if (pal->is_light) {
        pal->text = 0xFF161618u;
        pal->muted = rgb_mix(bg, 0xFF161618u, 52, 100);
        pal->card = rgb_mix(bg, 0xFF000000u, 6, 100);
        pal->card_sel = has_accent ? rgb_mix(bg, accent, 22, 100) : rgb_mix(bg, 0xFF000000u, 14, 100);
        pal->divider = rgb_mix(bg, 0xFF000000u, 12, 100);
        pal->sel_text = 0xFF111114u;
    } else {
        pal->text = 0xFFF5F5F7u;
        pal->muted = rgb_mix(bg, 0xFFFFFFFFu, 52, 100);
        pal->card = rgb_mix(bg, 0xFFFFFFFFu, 6, 100);
        pal->card_sel = has_accent ? rgb_mix(bg, accent, 24, 100) : rgb_mix(bg, 0xFFFFFFFFu, 16, 100);
        pal->divider = rgb_mix(bg, 0xFFFFFFFFu, 11, 100);
        pal->sel_text = 0xFFFFFFFFu;
    }
}

/* --- Framebuffer (/dev/fb0) + stb_truetype UTF-8 renderer --- */
typedef struct {
    int fd;
    uint8_t *mem;
    size_t bytes;
    struct fb_fix_screeninfo fix;
    struct fb_var_screeninfo var;
    unsigned orig_yoff, back_yoff;
    uint32_t buf[LOGICAL_W * LOGICAL_H];
} fb_t;

typedef struct {
    unsigned char *data;
    stbtt_fontinfo info;
    int ok;
    int ascent, descent, line_gap;
} ttf_t;

static void ttf_load(ttf_t *t, const char *path) {
    memset(t, 0, sizeof(*t));
    FILE *f = fopen(path, "rb");
    if (!f) return;
    fseek(f, 0, SEEK_END);
    long sz = ftell(f);
    if (sz <= 0 || sz > (16L << 20)) { fclose(f); return; }
    fseek(f, 0, SEEK_SET);
    t->data = (unsigned char *)malloc((size_t)sz);
    if (!t->data) { fclose(f); return; }
    if (fread(t->data, 1, (size_t)sz, f) != (size_t)sz) {
        free(t->data); t->data = NULL; fclose(f); return;
    }
    fclose(f);
    if (!stbtt_InitFont(&t->info, t->data, 0)) {
        free(t->data); t->data = NULL; return;
    }
    stbtt_GetFontVMetrics(&t->info, &t->ascent, &t->descent, &t->line_gap);
    t->ok = 1;
}

static void ttf_free(ttf_t *t) {
    if (t->data) { free(t->data); t->data = NULL; }
    t->ok = 0;
}

static int fb_open(fb_t *fb) {
    memset(fb, 0, sizeof(*fb));
    fb->fd = open("/dev/fb0", O_RDWR | O_CLOEXEC);
    if (fb->fd < 0) return 0;
    if (ioctl(fb->fd, FBIOGET_VSCREENINFO, &fb->var) != 0 ||
        ioctl(fb->fd, FBIOGET_FSCREENINFO, &fb->fix) != 0 ||
        fb->var.xres != PANEL_W || fb->var.yres != PANEL_H ||
        fb->var.bits_per_pixel != 32) {
        close(fb->fd); fb->fd = -1; return 0;
    }
    fb->bytes = fb->fix.smem_len;
    if (fb->fix.line_length < PANEL_W * 4 ||
        fb->var.yres_virtual < PANEL_H ||
        fb->var.yoffset > fb->var.yres_virtual - PANEL_H ||
        fb->var.yres_virtual > fb->bytes / fb->fix.line_length) {
        close(fb->fd);
        return 0;
    }
    fb->mem = (uint8_t *)mmap(NULL, fb->bytes, PROT_READ | PROT_WRITE, MAP_SHARED, fb->fd, 0);
    if (fb->mem == MAP_FAILED) {
        fb->mem = NULL; close(fb->fd); fb->fd = -1; return 0;
    }
    fb->orig_yoff = fb->var.yoffset;
    fb->back_yoff = (fb->var.yres_virtual >= 2 * PANEL_H) ? (fb->var.yoffset == 0 ? PANEL_H : 0) : 0;
    return 1;
}

static void fb_present(fb_t *fb) {
    if (fb->fd < 0 || !fb->mem) return;
    size_t off = (size_t)fb->back_yoff * fb->fix.line_length;
    uint8_t *dst = fb->mem + off;
    size_t stride = fb->fix.line_length;
    for (unsigned ly = 0; ly < LOGICAL_H; ly++) {
        unsigned px = PANEL_W - 1 - ly;
        const uint32_t *src_row = fb->buf + ly * LOGICAL_W;
        for (unsigned lx = 0; lx < LOGICAL_W; lx++) {
            uint32_t c = src_row[lx];
            memcpy(dst + lx * stride + px * 4, &c, 4);
        }
    }
    if (fb->var.yres_virtual >= 2 * PANEL_H) {
        fb->var.yoffset = fb->back_yoff;
        ioctl(fb->fd, FBIOPAN_DISPLAY, &fb->var);
        fb->back_yoff = fb->back_yoff ? 0 : PANEL_H;
    }
}

static void fb_close(fb_t *fb) {
    if (fb->fd >= 0) {
        if (fb->var.yoffset != fb->orig_yoff) {
            fb->var.yoffset = fb->orig_yoff;
            ioctl(fb->fd, FBIOPAN_DISPLAY, &fb->var);
        }
        if (fb->mem) munmap(fb->mem, fb->bytes);
        close(fb->fd);
    }
    fb->fd = -1;
    fb->mem = NULL;
}

static inline void blend_px(fb_t *fb, int x, int y, uint32_t col, unsigned a) {
    if (x < 0 || x >= LOGICAL_W || y < 0 || y >= LOGICAL_H || a == 0) return;
    uint32_t *dst = &fb->buf[y * LOGICAL_W + x];
    if (a >= 255) { *dst = col; return; }
    uint32_t bg = *dst;
    unsigned inv = 255 - a;
    unsigned r = (((col >> 16) & 255) * a + ((bg >> 16) & 255) * inv) / 255;
    unsigned g = (((col >> 8) & 255) * a + ((bg >> 8) & 255) * inv) / 255;
    unsigned b = ((col & 255) * a + (bg & 255) * inv) / 255;
    *dst = 0xFF000000u | (r << 16) | (g << 8) | b;
}

static void fill_rect(fb_t *fb, int x, int y, int w, int h, uint32_t col) {
    if (x < 0) { w += x; x = 0; }
    if (y < 0) { h += y; y = 0; }
    if (x + w > LOGICAL_W) w = LOGICAL_W - x;
    if (y + h > LOGICAL_H) h = LOGICAL_H - y;
    for (int j = y; j < y + h; j++) {
        uint32_t *row = fb->buf + j * LOGICAL_W + x;
        for (int i = 0; i < w; i++) row[i] = col;
    }
}

static void fill_rrect(fb_t *fb, int x, int y, int w, int h, int rad, uint32_t col) {
    if (rad <= 0) { fill_rect(fb, x, y, w, h, col); return; }
    if (rad * 2 > w) rad = w / 2;
    if (rad * 2 > h) rad = h / 2;
    for (int j = 0; j < h; j++) {
        int dy = (j < rad) ? (rad - 1 - j) : (j >= h - rad) ? (j - (h - rad)) : 0;
        int inset = 0;
        if (dy > 0) {
            int dx = (int)sqrtf((float)(rad * rad - dy * dy));
            inset = rad - dx;
        }
        fill_rect(fb, x + inset, y + j, w - 2 * inset, 1, col);
    }
}

static int utf8_next(const char **ps) {
    const unsigned char *s = (const unsigned char *)*ps;
    if (!*s) return 0;
    unsigned c = *s++;
    if (c < 0x80) { *ps = (const char *)s; return (int)c; }
    if ((c & 0xE0) == 0xC0 && s[0]) {
        int cp = ((c & 0x1F) << 6) | (s[0] & 0x3F);
        *ps = (const char *)(s + 1);
        return cp;
    }
    if ((c & 0xF0) == 0xE0 && s[0] && s[1]) {
        int cp = ((c & 0x0F) << 12) | ((s[0] & 0x3F) << 6) | (s[1] & 0x3F);
        *ps = (const char *)(s + 2);
        return cp;
    }
    if ((c & 0xF8) == 0xF0 && s[0] && s[1] && s[2]) {
        int cp = ((c & 0x07) << 18) | ((s[0] & 0x3F) << 12) | ((s[1] & 0x3F) << 6) | (s[2] & 0x3F);
        *ps = (const char *)(s + 3);
        return cp;
    }
    *ps = (const char *)s;
    return '?';
}

static int draw_ttf_text(fb_t *fb, const ttf_t *t, int x, int y_top, float px,
                         const char *s, uint32_t col, int max_x) {
    if (!t->ok || !s || !*s) return x;
    float scale = stbtt_ScaleForPixelHeight(&t->info, px);
    int baseline = y_top + (int)(t->ascent * scale + 0.5f);
    float cur_x = (float)x;
    const char *p = s;
    while (*p) {
        int cp = utf8_next(&p);
        if (!cp) break;
        int adv = 0, lsb = 0;
        stbtt_GetCodepointHMetrics(&t->info, cp, &adv, &lsb);
        int x0, y0, x1, y1;
        stbtt_GetCodepointBitmapBox(&t->info, cp, scale, scale, &x0, &y0, &x1, &y1);
        int gw = x1 - x0, gh = y1 - y0;
        if ((int)cur_x + x1 > max_x) break;
        if (gw > 0 && gh > 0) {
            unsigned char *bmp = stbtt_GetCodepointBitmap(&t->info, scale, scale, cp, &gw, &gh, &x0, &y0);
            if (bmp) {
                int gx = (int)cur_x + x0;
                int gy = baseline + y0;
                for (int r = 0; r < gh; r++) {
                    for (int c = 0; c < gw; c++) {
                        unsigned a = bmp[r * gw + c];
                        if (a) blend_px(fb, gx + c, gy + r, col, a);
                    }
                }
                stbtt_FreeBitmap(bmp, NULL);
            }
        }
        cur_x += adv * scale;
    }
    return (int)(cur_x + 0.5f);
}

enum view { COLLECTIONS, IMAGES, PREVIEW, ONLINE, HOME, LOCAL, BOOT_ONLINE, BOOT_PREVIEW };
struct item { char name[256], label[256], owner[132]; };
struct browser {
    struct item *items;
    size_t count, index, parent_index;
    char collection[256], message[100];
    enum view view;
    uint32_t *picture;
    pid_t worker;
    int refreshing;
    int category;
    int root;
    int dirty,apply_requested;
    unsigned char *animation;
    int *delays, frames, frame;
    long long next_frame;
    char preview_name[256], boot_file[96];
    int preview_category;
    int confirm_remove;
};
static int compare(const void *a, const void *b) {
    return strcasecmp(((const struct item *)a)->name, ((const struct item *)b)->name);
}
static int pixel_width(const char *name) {
    const char *ext=strrchr(name,'.');
    if (ext && !strcmp(ext,".rgba8888")) return 4;
    return ext && !strcmp(ext,".rgb565") ? 2 : 0;
}
static int collection_fd(const struct browser *b) {
    return openat(b->root,b->collection,O_RDONLY|O_DIRECTORY|O_NOFOLLOW|O_CLOEXEC);
}
static int load_items(struct browser *b, enum view view) {
    if(b->root<0)b->root=open(PACKS,O_RDONLY|O_DIRECTORY|O_NOFOLLOW);
    int fd=view==COLLECTIONS ? openat(b->root,".",O_RDONLY|O_DIRECTORY) : collection_fd(b);
    DIR *dir=fd<0 ? NULL : fdopendir(fd);
    if (!dir) {if(fd>=0)close(fd);return 0;}
    struct item *items=NULL; size_t n=0,capacity=0; int ok=1;
    struct pack current;if(view==IMAGES&&!pack_marker(fd,b->collection,&current)){closedir(dir);return 0;}
    for (;;) {
        errno=0;
        struct dirent *entry=readdir(dir);
        if (!entry) {ok=!errno;break;}
        const char *name=entry->d_name;
        if (*name=='.' || strlen(name)>=sizeof(items->name)) continue;
        struct stat st;
        if (fstatat(fd,name,&st,AT_SYMLINK_NOFOLLOW)) continue;
        if (view==COLLECTIONS) {
            if (!S_ISDIR(st.st_mode)) continue;
            int sub=openat(fd,name,O_RDONLY|O_DIRECTORY|O_NOFOLLOW);
            if (sub<0) continue;
            struct pack p;int marked=pack_marker(sub,name,&p);
            close(sub);
            if(!marked) continue;
        } else {
            int width=wall_width(&current);char id[65];
            if (!wall_id(&current,name,id) || !S_ISREG(st.st_mode) || st.st_size!=375*320*width) continue;
        }
        if (n==capacity) {
            if(capacity>=4096) {ok=0;break;}
            capacity=capacity?capacity*2:32;
            void *p=realloc(items,capacity*sizeof(*items));
            if(!p){ok=0;break;}
            items=p;
        }
        memset(&items[n],0,sizeof items[n]);strcpy(items[n].name,name); strcpy(items[n].label,name);
        char *end=view==IMAGES?strrchr(items[n].label,'.'):strstr(items[n].label,"-2-");
        if(end)*end=0;
        for(char *p=items[n].label;*p;p++) if(*p=='-')*p=' ';
        n++;
    }
    closedir(dir);
    if(!ok){free(items);return 0;}
    if(n>1)qsort(items,n,sizeof(*items),compare);
    free(b->items); b->items=items;b->count=n;b->index=0;b->view=view;
    strcpy(b->message,n?"":"No installed wallpapers");
    return 1;
}
static int load_picture(struct browser *b) {
    const char *owner=b->items[b->index].owner[0]?b->items[b->index].owner:b->collection;
    int dir=openat(b->root,owner,O_RDONLY|O_DIRECTORY|O_NOFOLLOW|O_CLOEXEC);
    if(dir<0)return 0;
    const char *name=b->items[b->index].name;
    int fd=openat(dir,name,O_RDONLY|O_NOFOLLOW|O_NONBLOCK);close(dir);
    if(fd<0)return 0;
    FILE *f=fdopen(fd,"rb");
    if(!f){close(fd);return 0;}
    int width=pixel_width(name);
    struct stat st;
    int ok=width && !fstat(fd,&st) && S_ISREG(st.st_mode) && st.st_size==375*320*width;
    uint8_t row[375*4];
    for(int y=0;ok && y<320;y++){
        if(fread(row,width,375,f)!=375){ok=0;break;}
        for(int x=0;x<375;x++){
            const uint8_t *p=row+x*width;unsigned r,g,blue;
            if(width==4){r=p[0];g=p[1];blue=p[2];}
            else{unsigned v=p[0]|(unsigned)p[1]<<8;r=(v>>11)*255/31;g=((v>>5)&63)*255/63;blue=(v&31)*255/31;}
            b->picture[y*375+x]=0xff000000u|(r<<16)|(g<<8)|blue;
        }
    }
    fclose(f);return ok;
}
static int load_all(struct browser *b,int only_favorites){
 if(b->root<0)b->root=open(PACKS,O_RDONLY|O_DIRECTORY|O_NOFOLLOW);
 char (*fav)[132]=calloc(FAV_MAX,sizeof *fav),(*seen)[132]=calloc(4096,sizeof *seen);if(!fav||!seen){free(fav);free(seen);return 0;}
 int nf=read_favorites(PACKS "/.favorites.tsv",fav);if(nf<0){free(fav);free(seen);return 0;}
 int root=openat(b->root,".",O_RDONLY|O_DIRECTORY);DIR *dir=root<0?NULL:fdopendir(root);
 if(!dir){if(root>=0)close(root);free(fav);free(seen);return 0;}
 struct item *items=calloc(4096,sizeof *items);if(!items){closedir(dir);free(fav);free(seen);return 0;}
 size_t n=0;struct dirent *ent;
 while(n<4096&&(ent=readdir(dir))){
  if(!collection_name(ent->d_name))continue;
  int fd=openat(root,ent->d_name,O_RDONLY|O_DIRECTORY|O_NOFOLLOW);if(fd<0)continue;
  struct pack p;if(!pack_marker(fd,ent->d_name,&p)){close(fd);continue;}
  DIR *files=fdopendir(fd);if(!files){close(fd);continue;}struct dirent *file;
  while(n<4096&&(file=readdir(files))){
   char id[65],key[132];struct stat st;
   if(!wall_id(&p,file->d_name,id)||fstatat(fd,file->d_name,&st,AT_SYMLINK_NOFOLLOW)||!S_ISREG(st.st_mode)||st.st_size!=375*320*wall_width(&p))continue;
   snprintf(key,sizeof key,"%s/%s",p.id,id);
   if((only_favorites&&favorite_has(fav,nf,key)<0)||favorite_has(seen,(int)n,key)>=0)continue;
   strcpy(seen[n],key);strcpy(items[n].owner,ent->d_name);strcpy(items[n].name,file->d_name);strcpy(items[n].label,id);
   for(char *c=items[n].label;*c;c++)if(*c=='-')*c=' ';n++;
  }closedir(files);
 }closedir(dir);free(fav);free(seen);
 qsort(items,n,sizeof *items,compare);free(b->items);b->items=items;b->count=n;b->index=0;b->view=IMAGES;strcpy(b->message,n?"Centre: preview":"No matching wallpapers");return 1;
}
static int local_wall_action(struct browser *b,const char *mode){
 if(!b->count)return 0;const char *owner=b->items[b->index].owner[0]?b->items[b->index].owner:b->collection;
 pid_t pid=fork();if(pid<0)return 0;if(!pid){execl("/mnt/mmc/.toolbox/store","store",mode,owner,b->items[b->index].name,(char*)0);_exit(127);}
 int status;while(waitpid(pid,&status,0)<0)if(errno!=EINTR)return 0;return WIFEXITED(status)&&WEXITSTATUS(status)==0;
}
static int remove_wall_collection(const char *name){
 pid_t pid=fork();if(pid<0)return 0;if(!pid){execl("/mnt/mmc/.toolbox/store","store","remove",name,(char*)0);_exit(127);}
 int status;while(waitpid(pid,&status,0)<0)if(errno!=EINTR)return 0;return WIFEXITED(status)&&WEXITSTATUS(status)==0;
}
static const char *sections[]={"Installed Wallpapers","Download Wallpapers","Fonts","Now Playing Backgrounds","Default Album Art","Saved Boot Animations","CJK Fonts","Static Boot Logo","List Background","Languages","Icon Packs","Charging Animation","Save & Return","Download Boot Animations","Favourites","Lock Screen","All Wallpapers"};
static const char *folders[]={NULL,NULL,"fonts","backgrounds","covers","bootanimations","cjk-fonts","boot-logos","backdrops","lang","icons","charging",NULL,NULL,NULL,NULL,NULL};
#define SECTION_COUNT (sizeof sections/sizeof *sections)
#define APPLY_HELPER "/mnt/mmc/.toolbox-apply/q2-toolbox-apply"
static int helper_call(const char *mode,const char *kind,const char *name){pid_t pid=fork();if(pid<0)return 0;if(!pid){execl(APPLY_HELPER,APPLY_HELPER,mode,kind,name,(char*)0);_exit(127);}int status;while(waitpid(pid,&status,0)<0)if(errno!=EINTR)return 0;return WIFEXITED(status)&&WEXITSTATUS(status)==0;}
static int direct_apply(void){FILE *f=fopen("/tmp/q2-addon.caps","r");if(!f)return 0;char word[128];int ok=0;while(fscanf(f,"%127s",word)==1)if(!strcmp(word,"toolboxapply")){ok=1;break;}fclose(f);return ok&&!access(APPLY_HELPER,X_OK);}
static int finish_custom(struct browser *b){if(direct_apply()){b->apply_requested=1;return 0;}strcpy(b->message,"Boot to Toolbox Apply, then restart");b->dirty=0;return 1;}
static void home(struct browser *b){
    struct item *rows=calloc(SECTION_COUNT,sizeof(*rows));if(!rows)return;
    for(size_t i=0;i<SECTION_COUNT;i++)strcpy(rows[i].label,sections[i]);
    free(b->items);b->items=rows;b->count=SECTION_COUNT;b->index=b->category;b->view=HOME;strcpy(b->message,b->dirty?"Changes saved; choose Save & Return":"");
}
static int local_options(struct browser *b){
    b->preview_name[0]=0;
    int boot=b->category==5,pack=b->category==10||b->category==11;
    if(!boot&&(b->category==2||b->category==3))helper_call("--import",NULL,NULL);
    const char *base=boot?"/mnt/mmc":"/mnt/mmc/.toolbox";
    char path[384];snprintf(path,sizeof(path),"%s/%s",base,folders[b->category]);
    if(mkdir(base,0755)&&errno!=EEXIST)return 0;
    if(mkdir(path,0755)&&errno!=EEXIST)return 0;
    int fd=open(path,O_DIRECTORY|O_NOFOLLOW|O_RDONLY);if(fd<0)return 0;
    DIR *d=fdopendir(fd);if(!d){close(fd);return 0;}
    struct item *rows=calloc(129,sizeof(*rows));if(!rows){closedir(d);return 0;}
    size_t n=1;strcpy(rows[0].label,"Stock");
    struct dirent *e;
    while(n<129 && (e=readdir(d))){
        const char *name=e->d_name,*ext=strrchr(name,'.');struct stat st;
        if(*name=='.'||strlen(name)>120||strpbrk(name,"/\\\r\n")||strstr(name,"..")||fstatat(fd,name,&st,AT_SYMLINK_NOFOLLOW))continue;
        if(pack){if(!S_ISDIR(st.st_mode))continue;}
        else {if(!ext||!S_ISREG(st.st_mode)||st.st_size<1||st.st_size>(boot?524288:8388608)||(boot&&strlen(name)>=96))continue;
         if(boot?strcasecmp(ext,".gif"):(b->category==2||b->category==6)?strcasecmp(ext,".ttf"):b->category==9?strcasecmp(ext,".tsv"):strcasecmp(ext,".png")&&strcasecmp(ext,".jpg")&&strcasecmp(ext,".jpeg"))continue;}
        strcpy(rows[n].name,name);strcpy(rows[n++].label,name);
    }
    closedir(d);qsort(rows+1,n-1,sizeof(*rows),compare);
    free(b->items);b->items=rows;b->count=n;b->index=0;b->view=LOCAL;
    strcpy(b->message,boot?"Centre: set at startup":"Centre: save selection");
    if(!boot){
        snprintf(path,sizeof(path),"%s/active_%s.txt",base,folders[b->category]);
        FILE *f=fopen(path,"r");char saved[160];
        if(f){if(fgets(saved,sizeof(saved),f)){saved[strcspn(saved,"\r\n")]=0;
            for(size_t i=0;i<n;i++)if(!strcmp(saved,rows[i].name))b->index=i;}fclose(f);}
    }
    return 1;
}
static int firmware_animation(const char *mode,const char *path){
    pid_t pid=fork();if(pid<0)return 0;
    if(pid==0){execl("/usr/bin/q2animprep","q2animprep",mode,path,(char*)0);_exit(127);}
    int status;while(waitpid(pid,&status,0)<0)if(errno!=EINTR)return 0;
    return WIFEXITED(status)&&!WEXITSTATUS(status);
}
static void save_local(struct browser *b){
    const char *name=b->items[b->index].name;
    char path[512];
    if(b->category==5){
        snprintf(path,sizeof(path),"/mnt/mmc/bootanimations/%s",name);
        int ok=*name?(firmware_animation("--preview",path)&&firmware_animation("--select",path)):
            firmware_animation("--default",NULL);
        strcpy(b->message,ok?"Startup screen set":"Could not set startup screen");return;
    }
    int ok=helper_call("--select",folders[b->category],name);
    if(ok)b->dirty=1;
    strcpy(b->message,!ok?"Invalid asset or save failed":b->category>=6?"Prepared; activation pending":"Saved. Back to menu.");
}
static long long milliseconds(void){struct timespec ts;clock_gettime(CLOCK_MONOTONIC,&ts);return (long long)ts.tv_sec*1000+ts.tv_nsec/1000000;}
static unsigned char *browser_read(const char *path,size_t limit,size_t *size){
 int fd=open(path,O_RDONLY|O_NOFOLLOW|O_NONBLOCK);if(fd<0)return NULL;struct stat st;unsigned char *d=NULL;
 FILE *f=fdopen(fd,"rb");if(!f){close(fd);return NULL;}
 if(!fstat(fd,&st)&&S_ISREG(st.st_mode)&&st.st_size>0&&(uint64_t)st.st_size<=limit){
  d=malloc((size_t)st.st_size);if(d&&fread(d,1,(size_t)st.st_size,f)!=(size_t)st.st_size){free(d);d=NULL;}
  if(d)*size=(size_t)st.st_size;
 }fclose(f);return d;
}
static void end_animation(struct browser *b){stbi_image_free(b->animation);stbi_image_free(b->delays);b->animation=NULL;b->delays=NULL;b->frames=0;b->view=BOOT_ONLINE;}
static int begin_animation(struct browser *b,const char *name){
 if(!boot_filename(name))return 0;
 char path[512];snprintf(path,sizeof path,"/mnt/mmc/bootanimations/%s",name);size_t n=0;unsigned char *d=browser_read(path,BOOT_MAX,&n);
 if(!d||!boot_validate(d,n)){free(d);return 0;}
 int w,h,c,z=0;int *delays=NULL;unsigned char *frames=stbi_load_gif_from_memory(d,(int)n,&delays,&w,&h,&z,&c,4);free(d);
 if(!frames||w!=375||h!=320||z<1||z>46){stbi_image_free(frames);stbi_image_free(delays);return 0;}
 b->animation=frames;b->delays=delays;b->frames=z;b->frame=0;b->next_frame=milliseconds()+100;if(name!=b->boot_file)strcpy(b->boot_file,name);b->view=BOOT_PREVIEW;return 1;
}
static int boot_online(struct browser *b){
 FILE *f=fopen("/mnt/mmc/.toolbox/boot-catalog.txt","r");struct boot_entry rows[64];int n=f?boot_catalog(f,rows):0;if(f)fclose(f);
 if(n<0)return 0;struct item *items=calloc(n?n:1,sizeof(*items));if(!items)return 0;
 for(int i=0;i<n;i++){strcpy(items[i].name,rows[i].file);strcpy(items[i].label,rows[i].title);}
 free(b->items);b->items=items;b->count=n;b->index=0;b->view=BOOT_ONLINE;strcpy(b->message,n?"Centre: preview   Play: refresh":"Play: download catalog");return 1;
}
static void local_preview(struct browser *b,fb_t *fb,palette_t *pal,ttf_t *font){
 if(b->category!=3&&b->category!=4&&b->category!=7&&b->category!=8)return;
 const char *name=b->items[b->index].name;
 if(b->preview_category!=b->category||strcmp(b->preview_name,name)){
  b->preview_category=b->category;strcpy(b->preview_name,name);
  memset(b->picture,0,128*98*4);
  if(*name){
   char path[512];snprintf(path,sizeof path,"/mnt/mmc/.toolbox/%s/%s",folders[b->category],name);
   size_t n=0;unsigned char *d=browser_read(path,8u*1024*1024,&n);int w,h,c;
   if(d&&stbi_info_from_memory(d,(int)n,&w,&h,&c)&&w>0&&h>0&&(uint64_t)w*h<=2097152){
    unsigned char *p=stbi_load_from_memory(d,(int)n,&w,&h,&c,4);
    if(p){int sw=w,sh=h;if(sw*98>sh*128)sw=sh*128/98;else sh=sw*98/128;if(!sw)sw=1;if(!sh)sh=1;
     for(int y=0;y<98;y++)for(int x=0;x<128;x++){unsigned char *v=p+4*((((h-sh)/2+y*sh/98)*w)+(w-sw)/2+x*sw/128);b->picture[y*128+x]=0xff000000u|((uint32_t)v[0]<<16)|((uint32_t)v[1]<<8)|v[2];}
     stbi_image_free(p);
    }
   }free(d);
  }
 }
 fill_rect(fb,228,65,128,98,pal->card);
 if(*name&&b->picture[0])for(int y=0;y<98;y++)memcpy(fb->buf+(65+y)*375+228,b->picture+y*128,128*4);
 draw_ttf_text(fb,font,229,168,13,*name?"Live preview":"Stock",pal->muted,360);
}
static void paint(struct browser *b,fb_t *fb,ttf_t *font,palette_t *pal) {
    if(b->view==BOOT_PREVIEW&&b->animation){unsigned char *p=b->animation+(size_t)b->frame*375*320*4;for(int i=0;i<375*320;i++)fb->buf[i]=0xff000000u|((uint32_t)p[4*i]<<16)|((uint32_t)p[4*i+1]<<8)|p[4*i+2];fill_rect(fb,0,288,375,32,pal->bg);draw_ttf_text(fb,font,20,294,14,"Centre: use at startup   Back: close",pal->text,355);}
    else if(b->view==PREVIEW){memcpy(fb->buf,b->picture,sizeof(fb->buf));fill_rect(fb,0,288,375,32,pal->bg);draw_ttf_text(fb,font,15,294,14,b->message[0]?b->message:b->category==15?"Play: lock screen   Back: close":"Play: favourite   Back: close",pal->text,360);}
    else {
        fill_rect(fb,0,0,375,320,pal->bg);
        draw_ttf_text(fb,font,32,8,23,b->view==HOME?"Toolbox":b->view==LOCAL?sections[b->category]:b->view==COLLECTIONS?"My Wallpapers":b->view==ONLINE?"Download Wallpapers":b->view==BOOT_ONLINE?"Boot Animations":"Collection",pal->text,351);
        int preview=b->view==LOCAL&&(b->category==3||b->category==4||b->category==7||b->category==8);
        size_t top=b->index/6*6;
        for(size_t i=top;i<b->count && i<top+6;i++){
            int y=44+(int)(i-top)*38;
            if(i==b->index)fill_rrect(fb,16,y,preview?200:343,36,8,pal->card_sel);
            draw_ttf_text(fb,font,30,y+4,20,b->items[i].label,i==b->index?pal->sel_text:pal->text,preview?214:345);
        }
        if(preview)local_preview(b,fb,pal,font);
        draw_ttf_text(fb,font,32,278,16,b->view==COLLECTIONS?(b->message[0]?b->message:"Play: remove collection"):b->message,pal->muted,345);
    }
    fb_present(fb);
}
static void move(struct browser *b,int delta) {
    if (!b->count)return;
    long i=(long)b->index+delta;
    b->index=i<0?0:(size_t)i>=b->count?b->count-1:(size_t)i;
}
#define APP "/mnt/mmc/.toolbox"
static int online(struct browser *b){
    FILE *f=fopen(APP "/catalog.txt","r");
    if(!f)f=fopen(APP "/bundled.txt","r");
    if(!f)return 0;
    struct pack packs[64];int n=catalog_read(f,packs);fclose(f);
    if(n<0)return 0;
    struct item *rows=calloc(n?n:1,sizeof(*rows));
    if(!rows)return 0;
    for(int i=0;i<n;i++){strcpy(rows[i].name,packs[i].id);strcpy(rows[i].label,packs[i].title);}
    free(b->items);b->items=rows;b->count=n;b->index=0;b->view=ONLINE;
    strcpy(b->message,"Centre: download   Play: refresh");return 1;
}
static void work(struct browser *b,int refresh){
    if(b->worker>0)return;
    pid_t pid=fork();
    if(pid==0){
        if(b->view==BOOT_ONLINE){if(refresh)execl(APP "/store","store","boot-refresh",(char*)0);else execl(APP "/store","store","boot-get",b->items[b->index].name,(char*)0);}
        else if(refresh)execl(APP "/store","store","refresh",(char*)0);
        else execl(APP "/store","store","install",b->items[b->index].name,(char*)0);
        _exit(127);
    }
    if(pid<0){strcpy(b->message,"Could not start download");return;}
    b->worker=pid;b->refreshing=refresh+(b->view==BOOT_ONLINE?2:0);
    if(b->view==BOOT_ONLINE&&!refresh)strcpy(b->boot_file,b->items[b->index].name);
    strcpy(b->message,refresh?"Refreshing catalog...":"Downloading collection...");
}
static int press(struct browser *b,int key) {
    if(b->view==HOME){
        if(key==170)return b->dirty?finish_custom(b):0;
        if(key==222||key==223)move(b,key==222?-1:1);
        if(key==218){
            b->category=b->index;
            if(b->category==0){if(!load_items(b,COLLECTIONS))strcpy(b->message,"No installed collections");}
            else if(b->category==1){if(!online(b))strcpy(b->message,"Catalog unavailable");}
            else if(b->category==12)return finish_custom(b);
            else if(b->category==13){if(boot_online(b)&&!b->count)work(b,1);}
            else if(b->category>=14){if(!load_all(b,b->category==14))strcpy(b->message,"Could not load wallpapers");}
            else if(!local_options(b))strcpy(b->message,"Could not read folder");
        }
        return 1;
    }
    if(b->view==BOOT_PREVIEW){if(key==218){char path[512];snprintf(path,sizeof path,"/mnt/mmc/bootanimations/%s",b->boot_file);int ok=firmware_animation("--preview",path)&&firmware_animation("--select",path);end_animation(b);strcpy(b->message,ok?"Startup screen set":"Saved; select in firmware Startup Screen");}else if(key==170)end_animation(b);return 1;}
    if(b->view==BOOT_ONLINE){if(b->worker>0){if(key==170)kill(b->worker,SIGTERM);return 1;}if(key==170)home(b);else if(key==171)work(b,1);else if(key==218&&b->count)work(b,0);else if(key==222||key==223)move(b,key==222?-1:1);return 1;}
    if(b->view==LOCAL){
        if(key==170)home(b);
        else if(key==222||key==223)move(b,key==222?-1:1);
        else if(key==218)save_local(b);
        else if(key==171)local_options(b);
        return 1;
    }
    if(b->view==COLLECTIONS&&key==171&&b->count){if(b->confirm_remove){int ok=remove_wall_collection(b->items[b->index].name);if(ok)load_items(b,COLLECTIONS);strcpy(b->message,ok?"Collection removed":"Removal refused");b->confirm_remove=0;}else{b->confirm_remove=1;strcpy(b->message,"Play again to remove collection");}return 1;}
    if(b->confirm_remove){b->confirm_remove=0;b->message[0]=0;}
    if(key==171&&(b->view==IMAGES||b->view==PREVIEW)){int ok=local_wall_action(b,b->category==15?"lockscreen":"favorite");strcpy(b->message,ok?(b->category==15?"Lock screen updated":"Favourites updated"):"Could not update wallpaper");if(ok&&b->category==14)load_all(b,1);return 1;}
    if(b->view==ONLINE){
        if(key==170)home(b);
        else if(key==171)work(b,1);
        else if(key==218 && b->count)work(b,0);
        else if(key==222||key==223)move(b,key==222?-1:1);
        return 1;
    }
    if(key==170){
        if(b->view==COLLECTIONS){home(b);return 1;}
        if(b->view==PREVIEW){b->view=IMAGES;b->message[0]=0;}
        else if(b->category>=14)home(b);
        else if(load_items(b,COLLECTIONS))move(b,(int)b->parent_index);
    } else if(key==222||key==223){
        size_t old=b->index;
        move(b,key==222?-1:1);
        if(b->view==PREVIEW && !load_picture(b)){b->index=old;b->view=IMAGES;}
    } else if(key==218 && b->count){
        if(b->view==COLLECTIONS){
            strcpy(b->collection,b->items[b->index].name);
            b->parent_index=b->index;
            if(!load_items(b,IMAGES))strcpy(b->message,"Could not open collection");
        } else if(b->view==IMAGES){
            if(load_picture(b)){b->view=PREVIEW;b->message[0]=0;}
            else strcpy(b->message,"Could not read wallpaper");
        } else b->view=IMAGES;
    }
    return 1;
}
static volatile sig_atomic_t stopped;
static void finish(int signal_number){(void)signal_number;stopped=1;}
static int sensitivity(void) {
    FILE *f=fopen("/mnt/data/config.ini","r");
    char line[256];int section=0,units=448;
    while(f && fgets(line,sizeof(line),f)){
        line[strcspn(line,"\r\n")]=0;
        if(line[0]=='[')section=!strcmp(line,"[Q2POD]");
        int pct;char tail;
        if(section && sscanf(line,"WHEELSENSITIVITY=%d%c",&pct,&tail)==1 && pct>=10 && pct<=200 && pct%10==0)
            units=(448*50+pct/2)/pct;
    }
    if(f)fclose(f);
    return units;
}
static int run(struct browser *b) {
    static fb_t fb;ttf_t font;palette_t pal;
    ttf_load(&font,FONT_PATH);
    if(!font.ok||!fb_open(&fb)){ttf_free(&font);return 1;}
    load_palette(&pal);
    struct sockaddr_un addr={.sun_family=AF_UNIX,.sun_path=INPUT};
    int fd=socket(AF_UNIX,SOCK_DGRAM,0),result=1;
    if(fd<0)goto done;
    unlink(INPUT);
    if(bind(fd,(struct sockaddr*)&addr,sizeof(addr)))goto done;
    struct sigaction sa={.sa_handler=finish};sigemptyset(&sa.sa_mask);
    sigaction(SIGTERM,&sa,NULL);sigaction(SIGINT,&sa,NULL);
    result=0;int carry=0,units=sensitivity();long long last=0;
    while(!stopped){
        if(b->view==BOOT_PREVIEW&&milliseconds()>=b->next_frame){b->frame=(b->frame+1)%b->frames;int delay=b->delays?b->delays[b->frame]:100;b->next_frame=milliseconds()+(delay<100?100:delay);}
        paint(b,&fb,&font,&pal);
        if(b->worker>0){
            int status;
            if(waitpid(b->worker,&status,WNOHANG)==b->worker){
                b->worker=0;
                int ok=WIFEXITED(status)&&!WEXITSTATUS(status);
                if(b->refreshing>=2){if(ok&&b->view==BOOT_ONLINE){if(b->refreshing==3)ok=boot_online(b);else ok=begin_animation(b,b->boot_file);}if(!ok)strcpy(b->message,"Boot download or preview failed");continue;}
                if(ok && b->refreshing && b->view==ONLINE)ok=online(b);
                if(ok && !b->refreshing && b->view==COLLECTIONS)load_items(b,COLLECTIONS);
                strcpy(b->message,!ok?"Download failed or already installed":b->refreshing?"Catalog updated":"Collection installed");
                continue;
            }
            struct pollfd pollfd={fd,POLLIN,0};
            if(poll(&pollfd,1,200)<=0)continue;
        }
        if(b->view==BOOT_PREVIEW){struct pollfd pfd={fd,POLLIN,0};if(poll(&pfd,1,25)<=0)continue;}
        char msg[256];ssize_t n=recv(fd,msg,sizeof(msg)-1,0);
        if(n<0){if(errno==EINTR)continue;result=1;break;}
        msg[n]=0;
        int k,x,y;
        if(sscanf(msg,"k u %d",&k)==1){carry=0;if(!press(b,k))break;}
        else if(sscanf(msg,"w %d",&k)==1 && b->view!=PREVIEW&&b->view!=BOOT_PREVIEW){
            struct timespec ts;clock_gettime(CLOCK_MONOTONIC,&ts);
            long long now=(long long)ts.tv_sec*1000+ts.tv_nsec/1000000;
            if(now-last>140 || (k>0&&carry<0) || (k<0&&carry>0))carry=0;
            last=now;carry+=(k>200?200:k< -200?-200:k)*16;
            if(carry/units&&b->confirm_remove){b->confirm_remove=0;b->message[0]=0;}
            move(b,-carry/units);carry%=units;
        } else if(sscanf(msg,"t u %d %d",&x,&y)==2){
            carry=0;
            if(b->view==BOOT_PREVIEW){if(y>=288)press(b,218);else end_animation(b);}
            else if(b->view==PREVIEW)b->view=IMAGES;
            else if(y>=44 && y<272){
                size_t i=b->index/6*6+(size_t)(y-44)/38;
                if(i<b->count){if(i==b->index){if(!press(b,218))break;}else {b->index=i;b->confirm_remove=0;}}
            }
        }
    }
    if(b->worker>0){kill(b->worker,SIGTERM);waitpid(b->worker,NULL,0);}
    unlink(INPUT);
done:
    if(fd>=0)close(fd);
    fb_close(&fb);ttf_free(&font);return b->apply_requested?82:result;
}
int main(int argc,char **argv){
    const int list=argc>=2 && !strcmp(argv[1],"--list");
    const char *dir=list && argc>=3?argv[2]:PACKS;
    struct browser b={.root=open(dir,O_RDONLY|O_DIRECTORY|O_NOFOLLOW)};
    int ok=load_items(&b,COLLECTIONS);
    if(list && argc==4 && ok){
        ok=0;
        for(size_t i=0;i<b.count;i++)if(!strcmp(argv[3],b.items[i].name)){
            strcpy(b.collection,b.items[i].name);ok=load_items(&b,IMAGES);break;
        }
    }
    int result=1;
    if(list){
        if(ok){for(size_t i=0;i<b.count;i++)puts(b.items[i].name);result=0;}
    }else{
        home(&b);
        b.picture=malloc(375*320*sizeof(*b.picture));
        if(b.picture)result=run(&b);
    }
    if(b.root>=0)close(b.root);
    stbi_image_free(b.animation);stbi_image_free(b.delays);free(b.picture);free(b.items);return result;
}
