#ifndef TOOLBOX_WALLPAPER_H
#define TOOLBOX_WALLPAPER_H
#include <fcntl.h>
#include <unistd.h>
#include <sys/stat.h>
#define FAV_MAX 1024
static int collection_name(const char *s){
 size_t n=strlen(s);return n&&n<=129&&*s!='.'&&!strstr(s,"..")&&strspn(s,"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789._-")==n;
}
static int pack_marker(int fd,const char *name,struct pack *out){
 if(!collection_name(name))return 0;
 int f=openat(fd,".pack",O_RDONLY|O_NONBLOCK|O_NOFOLLOW);if(f<0)return 0;
 struct stat st;char data[1024];size_t n=0;int ok=0;FILE *in=fdopen(f,"rb");
 if(!in){close(f);return 0;}
 if(!fstat(f,&st)&&S_ISREG(st.st_mode)&&st.st_size>0&&st.st_size<(off_t)sizeof data)n=fread(data,1,(size_t)st.st_size,in);
 fclose(in);if(!n||n!=(size_t)st.st_size||memchr(data,0,n))return 0;
 data[n]=0;char *row=strchr(data,'\n');if(!row||row-data!=64)return 0;*row++=0;
 char *id_end=strchr(row,'\t'),*title_end=id_end?strchr(id_end+1,'\t'):NULL;
 if(!title_end)return 0;
 char catalog[1100];int len=snprintf(catalog,sizeof catalog,"AMBIENT-PACKS-%d\n%s",!strncmp(title_end+1,"2-",2)?2:1,row);
 if(len<=0||len>=(int)sizeof catalog)return 0;
 struct pack packs[64];FILE *mem=fmemopen(catalog,(size_t)len,"r");
 if(mem){ok=catalog_read(mem,packs)==1;fclose(mem);}
 if(ok){char key[132];snprintf(key,sizeof key,"%s-%s",packs[0].id,packs[0].version);ok=!strcmp(key,name)&&!strcmp(data,packs[0].digest);if(ok)*out=packs[0];}
 return ok;
}
static int wall_width(const struct pack *p){return !strncmp(p->version,"2-",2)?4:2;}
static int wall_id(const struct pack *p,const char *file,char id[65]){
 const char *ext=wall_width(p)==4?".rgba8888":".rgb565";
 size_t pre=strlen(p->id),n=strlen(file),suffix=strlen(ext);
 if(n<=pre+1+suffix||n-pre-1-suffix>64||strncmp(file,p->id,pre)||file[pre]!='-'||strcmp(file+n-suffix,ext))return 0;
 memcpy(id,file+pre+1,n-pre-1-suffix);id[n-pre-1-suffix]=0;return token_ok(id);
}
static int fav_key(const char *s){
 const char *sep=strchr(s,'/');if(!sep||sep-s>64)return 0;char p[65];memcpy(p,s,(size_t)(sep-s));p[sep-s]=0;return token_ok(p)&&token_ok(sep+1);
}
static int read_favorites(const char *path,char (*rows)[132]){
 int fd=open(path,O_RDONLY|O_NOFOLLOW|O_NONBLOCK);if(fd<0)return errno==ENOENT?0:-1;
 struct stat st;FILE *f=fdopen(fd,"r");if(!f){close(fd);return -1;}
 if(fstat(fd,&st)||!S_ISREG(st.st_mode)||st.st_size>128*1024){fclose(f);return -1;}
 char line[256];int n=0;
 while(fgets(line,sizeof line,f)){
  if(!strchr(line,'\n')&&!feof(f)){fclose(f);return -1;}
  line[strcspn(line,"\r\n")]=0;if(!fav_key(line))continue;
  int duplicate=0;for(int i=0;i<n;i++)if(!strcmp(rows[i],line))duplicate=1;
  if(!duplicate){if(n>=FAV_MAX){fclose(f);return -1;}strcpy(rows[n++],line);}
 }
 int ok=!ferror(f);fclose(f);return ok?n:-1;
}
static int favorite_has(char (*rows)[132],int n,const char *key){for(int i=0;i<n;i++)if(!strcmp(rows[i],key))return i;return -1;}
#endif
