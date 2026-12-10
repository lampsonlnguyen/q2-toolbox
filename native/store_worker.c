#define _GNU_SOURCE
#include "catalog.h"
#include "boot.h"
#include "miniz.h"
#include <curl/curl.h>
#include <dirent.h>
#include <signal.h>
#include <errno.h>
#include <fcntl.h>
#include <sys/stat.h>
#include <unistd.h>
/* Zig's current libc headers declare the post-2.33 stat entry points.
 * The Q2's glibc 2.28 exports the versioned compatibility entry points.
 * Keep host builds on their normal libc and use the o32 firmware ABI only here. */
#if defined(__mips__) && defined(__GLIBC__)
extern int __fxstat(int, int, struct stat *);
extern int __fxstatat(int, int, const char *, struct stat *, int);
#define fstat(fd, st) __fxstat(3, (fd), (st))
#define fstatat(fd, path, st, flags) __fxstatat(3, (fd), (path), (st), (flags))
#endif
#include "wallpaper.h"
#define STB_IMAGE_WRITE_IMPLEMENTATION
#include "stb_image_write.h"
extern unsigned char *SHA256(const unsigned char *,size_t,unsigned char *);
#define ORIGIN "https://raw.githubusercontent.com/lampsonlnguyen/q2-wallpapers/main/"
#define RELEASE "https://github.com/lampsonlnguyen/q2-wallpapers/releases/download/"
#ifndef CARD_ROOT
#define CARD_ROOT "/mnt/mmc"
#endif
#define CACHE CARD_ROOT "/.toolbox/catalog.txt"
#define PACKDIR CARD_ROOT "/lockscreenimage/packs"
struct buffer { unsigned char *data;size_t size,limit; };
static volatile sig_atomic_t cancelled;
static void cancel(int sig){(void)sig;cancelled=1;}
static int progress(void *ctx,curl_off_t a,curl_off_t b,curl_off_t c,curl_off_t d){
    (void)ctx;(void)a;(void)b;(void)c;(void)d;return cancelled;
}
static size_t receive(char *src,size_t size,size_t n,void *opaque){
    struct buffer *b=opaque;
    if(size && n>(b->limit-b->size)/size)return 0;
    size_t length=size*n;
    memcpy(b->data+b->size,src,length);b->size+=length;return length;
}
static int trusted(const char *url){
    const char *hosts[]={"https://github.com/","https://raw.githubusercontent.com/",
        "https://release-assets.githubusercontent.com/","https://objects.githubusercontent.com/",
        "https://github-releases.githubusercontent.com/"};
    for(size_t i=0;i<sizeof(hosts)/sizeof(*hosts);i++)
        if(!strncmp(url,hosts[i],strlen(hosts[i])))return 1;
    return 0;
}
static int fetch(const char *url,struct buffer *b){
    CURL *c=curl_easy_init();if(!c)return 0;
    char current[8192];int ok=0;
    if(strlen(url)>=sizeof(current))goto done;
    strcpy(current,url);
    if(curl_easy_setopt(c,CURLOPT_NOPROGRESS,0L)||curl_easy_setopt(c,CURLOPT_XFERINFOFUNCTION,progress)||
       curl_easy_setopt(c,CURLOPT_CAINFO,CARD_ROOT "/.toolbox/cacert.pem")||
       curl_easy_setopt(c,CURLOPT_USERAGENT,"q2-toolbox")||
       curl_easy_setopt(c,CURLOPT_TIMEOUT,180L)||curl_easy_setopt(c,CURLOPT_CONNECTTIMEOUT,15L)||
       curl_easy_setopt(c,CURLOPT_WRITEFUNCTION,receive)||curl_easy_setopt(c,CURLOPT_WRITEDATA,b))goto done;
    for(int redirects=0;redirects<=5 && trusted(current);redirects++){
        b->size=0;
        if(curl_easy_setopt(c,CURLOPT_URL,current)||curl_easy_perform(c))break;
        long status=0;
        if(curl_easy_getinfo(c,CURLINFO_RESPONSE_CODE,&status))break;
        if(status==200){ok=1;break;}
        char *next=NULL;
        if(status<300||status>=400||curl_easy_getinfo(c,CURLINFO_REDIRECT_URL,&next)||
           !next||strlen(next)>=sizeof(current))break;
        strcpy(current,next);
    }
done:
    curl_easy_cleanup(c);return ok;
}
static int refresh(void){
    struct buffer b={.limit=65536}; b.data=malloc(b.limit);
    if(!b.data)return 0;
    int ok=fetch(ORIGIN "catalog-v2.txt",&b)||fetch(ORIGIN "catalog.txt",&b);
    struct pack packs[64];
    FILE *in=ok?fmemopen(b.data,b.size,"r"):NULL;
    ok=in && !memchr(b.data,0,b.size) && catalog_read(in,packs)>=0;
    if(in)fclose(in);
    if(ok){
        char tmp[]=CACHE ".XXXXXX";int fd=mkstemp(tmp);
        if(fd<0)ok=0;
        else {
            ok=write(fd,b.data,b.size)==(ssize_t)b.size && !fsync(fd);
            if(close(fd)||!ok||rename(tmp,CACHE)){unlink(tmp);ok=0;}
        }
    }
    free(b.data);return ok;
}
static int directory(const char *path){
    if(mkdir(path,0755) && errno!=EEXIST)return 0;
    int fd=open(path,O_DIRECTORY|O_NOFOLLOW|O_RDONLY);
    if(fd<0)return 0;
    close(fd);return 1;
}
static int install(const struct pack *p){
    if(!directory(CARD_ROOT "/lockscreenimage")||!directory(PACKDIR))return 0;
    char target[512],url[512],digest[65];
    snprintf(target,sizeof(target),PACKDIR "/%s-%s",p->id,p->version);
    int existing=open(target,O_PATH|O_NOFOLLOW);
    if(existing>=0){close(existing);return 0;}
    if(errno!=ENOENT)return 0;
    snprintf(url,sizeof(url),RELEASE "%s/%s.zip",p->tag,p->id);
    struct buffer b={.limit=(size_t)p->bytes};b.data=malloc(b.limit);
    if(!b.data)return 0;
    unsigned char hash[32];int ok=0;
    if(!fetch(url,&b)||b.size!=b.limit||!SHA256(b.data,b.size,hash))goto done;
    for(int i=0;i<32;i++)snprintf(digest+2*i,3,"%02x",hash[i]);
    if(strcmp(digest,p->digest))goto done;
    mz_zip_archive z={0};
    if(!mz_zip_reader_init_mem(&z,b.data,b.size,0))goto done;
    char stage[]=PACKDIR "/.stage-XXXXXX";
    if(mz_zip_reader_get_num_files(&z)!=(unsigned)p->count||!mkdtemp(stage))goto zip_done;
    char names[40][160];int written=0;char file[768];
    const int rgba=!strncmp(p->version,"2-",2);
    const char *ext=rgba?".rgba8888":".rgb565";
    for(int i=0;i<p->count;i++){
        if(cancelled)goto cleanup;
        mz_zip_archive_file_stat entry;
        if(!mz_zip_reader_file_stat(&z,i,&entry)||entry.m_is_encrypted||entry.m_is_directory||
           entry.m_uncomp_size!=(unsigned)(375*320*(rgba?4:2)))goto cleanup;
        size_t prefix=strlen(p->id)+1;
        char *name=entry.m_filename;size_t len=strlen(name);
        if(mz_zip_reader_get_filename(&z,i,NULL,0)!=len+1 || len>=sizeof(names[0])||
           len<=prefix+strlen(ext)||strncmp(name,p->id,prefix-1)||name[prefix-1]!='-'||
           strcmp(name+len-strlen(ext),ext))goto cleanup;
        for(int j=0;j<written;j++)if(!strcasecmp(name,names[j]))goto cleanup;
        strcpy(names[written],name);
        name[len-strlen(ext)]=0;if(!token_ok(name+prefix))goto cleanup;
        snprintf(file,sizeof(file),"%s/%s",stage,names[written++]);
        if(!mz_zip_reader_extract_to_file(&z,i,file,0))goto cleanup;
    }
    snprintf(file,sizeof(file),"%s/.pack",stage);
    FILE *marker=fopen(file,"wx");
    if(!marker)goto cleanup;
    int marked=fprintf(marker,"%s\n%s\t%s\t%s\t%d\t%d\t%s\t%s\n",p->digest,p->id,p->title,
        p->version,p->count,p->bytes,p->digest,p->tag)>0;
    if(fclose(marker)||!marked||rename(stage,target))goto cleanup;
    ok=1;goto zip_done;
cleanup:
    snprintf(file,sizeof(file),"%s/.pack",stage);unlink(file);
    while(written){snprintf(file,sizeof(file),"%s/%s",stage,names[--written]);unlink(file);}
    rmdir(stage);
zip_done:
    mz_zip_reader_end(&z);
done:
    free(b.data);return ok;
}
#define BOOT_DIR CARD_ROOT "/bootanimations"
#define BOOT_CATALOG CARD_ROOT "/.toolbox/boot-catalog.txt"
static int write_boot_file(const char *path,const unsigned char *data,size_t n){
 char tmp[768];if(snprintf(tmp,sizeof tmp,"%s.XXXXXX",path)>=(int)sizeof tmp)return 0;
 int fd=mkstemp(tmp);if(fd<0)return 0;
 FILE *f=fdopen(fd,"wb");if(!f){close(fd);unlink(tmp);return 0;}
 int ok=fwrite(data,1,n,f)==n&&!fflush(f)&&!fsync(fd);if(fclose(f))ok=0;
 if(ok)ok=!rename(tmp,path);if(!ok)unlink(tmp);return ok;
}
static int refresh_boot(void){
 struct buffer b={.limit=65536};b.data=malloc(b.limit);if(!b.data)return 0;
 int ok=fetch(ORIGIN "assets/boot_animations/catalog.txt",&b);
 struct boot_entry rows[64];FILE *f=ok?fmemopen(b.data,b.size,"r"):NULL;
 ok=f&&!memchr(b.data,0,b.size)&&boot_catalog(f,rows)>=0;if(f)fclose(f);
 if(ok)ok=write_boot_file(BOOT_CATALOG,b.data,b.size);free(b.data);return ok;
}
static int boot_hash_ok(const unsigned char *d,size_t n,const char *expected){
 unsigned char hash[32];char hex[65];if(!SHA256(d,n,hash))return 0;
 for(int i=0;i<32;i++)snprintf(hex+2*i,3,"%02x",hash[i]);return !strcmp(hex,expected);
}
static int get_boot(const char *name){
 if(!boot_filename(name)||!directory(BOOT_DIR))return 0;
 FILE *f=fopen(BOOT_CATALOG,"r");if(!f)return 0;struct boot_entry rows[64];int n=boot_catalog(f,rows);fclose(f);
 const struct boot_entry *entry=NULL;for(int i=0;i<n;i++)if(!strcmp(rows[i].file,name))entry=rows+i;if(!entry)return 0;
 struct buffer b={.limit=BOOT_MAX};b.data=malloc(b.limit);if(!b.data)return 0;
 char path[512],old[512],url[512];snprintf(path,sizeof path,BOOT_DIR "/%s",name);snprintf(old,sizeof old,CARD_ROOT "/.q2/bootanimations/%s",name);
 int ok=0;
 const char *candidates[]={path,old};for(int i=0;i<2&&!ok;i++){
  int fd=open(candidates[i],O_RDONLY|O_NOFOLLOW|O_NONBLOCK);if(fd<0)continue;
  struct stat st;FILE *in=fdopen(fd,"rb");if(!in){close(fd);continue;}
  if(!fstat(fd,&st)&&S_ISREG(st.st_mode)&&st.st_size>0&&st.st_size<=BOOT_MAX){
   b.size=fread(b.data,1,(size_t)st.st_size,in);ok=b.size==(size_t)st.st_size&&boot_hash_ok(b.data,b.size,entry->digest)&&boot_validate(b.data,b.size);
  }fclose(in);
 }
 if(!ok){snprintf(url,sizeof url,ORIGIN "assets/boot_animations/%s",name);ok=fetch(url,&b)&&boot_hash_ok(b.data,b.size,entry->digest)&&boot_validate(b.data,b.size);}
 if(ok&&!cancelled)ok=write_boot_file(path,b.data,b.size);else ok=0;
 free(b.data);return ok;
}
#include "wallpaper_worker.h"
int main(int argc,char **argv){
    signal(SIGTERM,cancel);signal(SIGINT,cancel);
    if(argc==2 && !strcmp(argv[1],"refresh"))return !refresh();
    if(argc==2 && !strcmp(argv[1],"boot-refresh"))return !refresh_boot();
    if(argc==3 && !strcmp(argv[1],"boot-get"))return !get_boot(argv[2]);
    if(argc==4&&(!strcmp(argv[1],"favorite")||!strcmp(argv[1],"lockscreen")))return !wall_action(argv[1],argv[2],argv[3]);
    if(argc==3&&!strcmp(argv[1],"remove"))return !remove_collection(argv[2]);
    if(argc!=3||strcmp(argv[1],"install"))return 2;
    FILE *f=fopen(CACHE,"r");if(!f)f=fopen(CARD_ROOT "/.toolbox/bundled.txt","r");
    if(!f)return 1;
    struct pack packs[64];int n=catalog_read(f,packs);fclose(f);
    for(int i=0;i<n;i++)if(!strcmp(packs[i].id,argv[2]))return !install(&packs[i]);
    return 1;
}
