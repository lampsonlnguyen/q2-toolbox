#define _GNU_SOURCE
#include <errno.h>
#include <fcntl.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <strings.h>
#include <sys/mount.h>
#include <sys/stat.h>
#include <unistd.h>

#define STBI_ONLY_PNG
#define STBI_ONLY_JPEG
#define STBI_ONLY_GIF
#define STBI_MAX_DIMENSIONS 4096
#define STB_IMAGE_IMPLEMENTATION
#include "stb_image.h"
#define STB_IMAGE_WRITE_IMPLEMENTATION
#include "stb_image_write.h"

#ifndef CARD
#define CARD "/mnt/mmc/.toolbox"
#endif
#define STAGE "/tmp/q2-toolbox-custom"
#define ASSETS "/release/assets/default/raw"
#define LIMIT (8u * 1024 * 1024)
struct asset { const char *source, *target; unsigned char *data; size_t size; };
static unsigned char *read_file(const char *path, size_t limit, size_t *size) {
    int fd = open(path, O_RDONLY | O_NOFOLLOW | O_NONBLOCK);
    if (fd < 0) return NULL;
    struct stat st;
    unsigned char *buf = NULL;
    if (fstat(fd, &st) || !S_ISREG(st.st_mode) || st.st_size < 1 || (uint64_t)st.st_size > limit) {
        errno = EINVAL;
    } else if ((buf = malloc((size_t)st.st_size + 1))) {
        size_t got = 0;
        while (got < (size_t)st.st_size) {
            ssize_t n = read(fd, buf + got, st.st_size - got);
            if (n < 0 && errno == EINTR) continue;
            if (n <= 0) { free(buf); buf = NULL; break; }
            got += n;
        }
        if (buf) { buf[got] = 0; *size = got; }
    }
    close(fd);
    return buf;
}
static uint32_t be32(const unsigned char *p) {
    return (uint32_t)p[0]<<24 | (uint32_t)p[1]<<16 | (uint32_t)p[2]<<8 | p[3];
}
static int valid_font(const unsigned char *p, size_t n) {
    static const char *tags[] = {"cmap","head","hhea","hmtx","maxp","loca","glyf"};
    if (n < 12 || be32(p) != 65536) return 0;
    unsigned count = (unsigned)p[4]*256 + p[5], found = 0;
    if (!count || count > 256 || n < 12 + count*16) return 0;
    for (unsigned i=0; i<count; ++i) {
        const unsigned char *t = p+12+i*16;
        size_t offset=be32(t+8), length=be32(t+12);
        if (offset > n || length > n-offset) return 0;
        for (unsigned j=0; j<7; ++j)
            if (length && !memcmp(t,tags[j],4)) found |= 1u<<j;
    }
    return found == 127;
}
// Return 1 for our mount, 0 for stock and -1 for a conflict or inspection error.
static int owned(const struct asset *a) {
    FILE *f=fopen("/proc/self/mountinfo","r");
    if (!f) return -1;
    char *line=NULL; size_t cap=0; int result=0;
    while (getline(&line,&cap,f)>=0) {
        char target[512];
        if (sscanf(line,"%*s %*s %*s %*s %511s",target)!=1 || strcmp(target,a->target)) continue;
        struct stat s,d;
        result=(!lstat(a->source,&s) && !stat(target,&d) && S_ISREG(s.st_mode) &&
                s.st_dev==d.st_dev && s.st_ino==d.st_ino) ? 1 : -1;
        break;
    }
    if (ferror(f)) result=-1;
    free(line); fclose(f); return result;
}
static int install_group(struct asset *a, size_t count) {
    for (size_t i=0;i<count;i++) {
        struct stat st;
        if (owned(&a[i])<0 || (a[i].data && (lstat(a[i].target,&st) || !S_ISREG(st.st_mode)))) return -1;
    }
    for (size_t i=0;i<count;i++) {
        int state=owned(&a[i]);
        if (state<0 || (state && umount(a[i].target))) return -1;
    }
    size_t i=0;
    for (;i<count;i++) {
        if (!a[i].data) continue;
        char tmp[]=STAGE "/stage-XXXXXX";
        int fd=mkstemp(tmp);
        if (fd<0) break;
        FILE *f=fdopen(fd,"wb");
        if (!f) {close(fd); unlink(tmp); break;}
        int ok=fwrite(a[i].data,1,a[i].size,f)==a[i].size && !fflush(f) && !fsync(fd);
        if (fclose(f) || !ok || rename(tmp,a[i].source) ||
            mount(a[i].source,a[i].target,NULL,MS_BIND,NULL)) {unlink(tmp); break;}
    }
    if (i==count) return 0;
    while (i>0) {--i; if (owned(&a[i])==1) umount(a[i].target);}
    return -1;
}
static int image_asset(struct asset *a, const unsigned char *pixels,int w,int h,int dw,int dh) {
    unsigned char *out=malloc((size_t)dw*dh*4);
    if (!out) return -1;
    int sw=w,sh=h;
    if (sw*dh>sh*dw) sw=sh*dw/dh; else sh=sw*dh/dw;
    if (!sw) sw=1;
    if (!sh) sh=1;
    for (int y=0;y<dh;y++) for (int x=0;x<dw;x++) {
        int sx=(w-sw)/2+x*sw/dw, sy=(h-sh)/2+y*sh/dh;
        memcpy(out+4*(y*dw+x),pixels+4*(sy*w+sx),4);
    }
    int length=0;
    a->data=stbi_write_png_to_mem(out,dw*4,dw,dh,4,&length);
    free(out); a->size=(size_t)length;
    return a->data ? 0 : -1;
}
static int patched_page(struct asset *a) {
    static const char *keys[]={"style:normal:bg_image","style:normal:bg_image_draw_type",
      "style:disable:bg_image","style:disable:bg_image_draw_type","style:focused:bg_image","style:focused:bg_image_draw_type"};
    size_t n=0;
    unsigned char *src=read_file(a->target,262144,&n);
    if (!src || n<54 || memcmp(src,"\x12\x12\x22\x11",4)) {free(src);return -1;}
    a->data=malloc(n+512);
    if (!a->data) {free(src);return -1;}
    size_t pos=52, out=52; memcpy(a->data,src,52);
    while (pos<n && src[pos]) {
        unsigned char *k=memchr(src+pos,0,n-pos);
        if (!k) break;
        unsigned char *v=memchr(k+1,0,(size_t)(src+n-k-1));
        if (!v) break;
        size_t end=(size_t)(v+1-src); int replace=0;
        for (int i=0;i<6;i++) if (!strcmp((char*)src+pos,keys[i])) replace=1;
        if (!replace) {memcpy(a->data+out,src+pos,end-pos);out+=end-pos;}
        pos=end;
    }
    if (pos>=n || src[pos]) {free(src);return -1;}
    for (int i=0;i<6;i++) {
        const char *val=i%2?"scale":"menu_coverflowdown";
        size_t len=strlen(keys[i])+1; memcpy(a->data+out,keys[i],len);out+=len;
        len=strlen(val)+1;memcpy(a->data+out,val,len);out+=len;
    }
    memcpy(a->data+out,src+pos,n-pos);a->size=out+n-pos;
    free(src);return 0;
}
#define COVER(name) {STAGE "/cover-" name ".png",ASSETS "/images/xx/" name ".png",NULL,0}
static int apply(const char *kind) {
    struct asset font[]={ {STAGE "/font.ttf",ASSETS "/fonts/default.ttf",NULL,0} };
    struct asset bg[]={ {STAGE "/np.png",ASSETS "/images/xx/menu_coverflowdown.png",NULL,0},
                        {STAGE "/playing_page.bin",ASSETS "/ui/playing_page.bin",NULL,0} };
    struct asset covers[]={COVER("play_defaultcover"),COVER("default_album_big"),COVER("default_album_flow"),
      COVER("default_album_home"),COVER("default_album_small"),COVER("default_bigcover"),COVER("default_smallcover")};
    const int sizes[]={166,98,160,290,52,292,140};
    struct asset *a=!strcmp(kind,"fonts")?font:!strcmp(kind,"covers")?covers:bg;
    int count=a==font?1:a==bg?2:7;
    char path[512];size_t n=0;
    snprintf(path,sizeof path,CARD "/active_%s.txt",kind);
    unsigned char *name=read_file(path,256,&n), *data=NULL,*pixels=NULL;
    int result=-1;
    if (!name && errno!=ENOENT) goto done;
    while (n && (name[n-1]=='\n'||name[n-1]=='\r')) name[--n]=0;
    if (n) {
        if (strlen((char*)name)!=n || n>120 || name[0]=='.' || strpbrk((char*)name,"/\\\r\n")) goto done;
        const char *ext=strrchr((char*)name,'.');
        if (!ext || (a==font ? strcasecmp(ext,".ttf") :
            strcasecmp(ext,".png") && strcasecmp(ext,".jpg") && strcasecmp(ext,".jpeg"))) goto done;
        snprintf(path,sizeof path,CARD "/%s/%s",kind,name);
        data=read_file(path,LIMIT,&n);
        if (!data) goto done;
        if (a==font) {
            if (!valid_font(data,n)) goto done;
            a->data=data; a->size=n; data=NULL;
        } else {
            int w,h,channels;
            if (!stbi_info_from_memory(data,n,&w,&h,&channels) || w<1 || h<1 ||
                w>4096 || h>4096 || w*h>2097152) goto done;
            pixels=stbi_load_from_memory(data,n,&w,&h,&channels,4);
            if (!pixels) goto done;
            if (a==bg) {
                if (image_asset(a,pixels,w,h,375,288) || patched_page(a+1)) goto done;
            } else for (int i=0;i<count;i++) if (image_asset(a+i,pixels,w,h,sizes[i],sizes[i])) goto done;
        }
    }
    result=install_group(a,count);
done:
    for (int i=0;i<count;i++) free(a[i].data);
    free(name);free(data);stbi_image_free(pixels);return result;
}
#include "custom_extra.h"
int main(int argc,char **argv) {
    if(argc==2&&!strcmp(argv[1],"--import"))return !import_legacy();
    if(argc==4&&!strcmp(argv[1],"--select"))return !select_asset(argv[2],argv[3]);
    if(argc!=1)return 2;
    struct stat st;
    if ((mkdir(STAGE,0700) && errno!=EEXIST) || lstat(STAGE,&st) ||
        !S_ISDIR(st.st_mode) || st.st_uid!=geteuid() || chmod(STAGE,0700)) return 1;
    const char *groups[]={"fonts","backgrounds","covers"};int status=0;
    for (size_t i=0;i<3;i++) if (apply(groups[i])) {fprintf(stderr,"Could not apply %s\n",groups[i]);status=1;}
    return status;
}
