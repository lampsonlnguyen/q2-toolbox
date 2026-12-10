/* Shared customization validation, staging and migration for the native helper.
 * Included after apply.c's bounded file, font and image functions. */
#include <dirent.h>
#include <ctype.h>
static const char *custom_kinds[]={"fonts","backgrounds","covers","cjk-fonts","boot-logos","backdrops","lang","icons","charging"};
static int known_kind(const char *k){for(size_t i=0;i<sizeof custom_kinds/sizeof *custom_kinds;i++)if(!strcmp(k,custom_kinds[i]))return 1;return 0;}
static int pack_kind(const char *k){return !strcmp(k,"icons")||!strcmp(k,"charging");}
static int safe_name(const char *n){return *n&&*n!='.'&&strlen(n)<=120&&!strstr(n,"..")&&!strpbrk(n,"/\\\r\n\t");}
static int safe_directory(const char *p){struct stat st;return (!mkdir(p,0755)||errno==EEXIST)&&!lstat(p,&st)&&S_ISDIR(st.st_mode);}
static int write_atomic(const char *path,const void *data,size_t n){
 char tmp[768];if(snprintf(tmp,sizeof tmp,"%s.XXXXXX",path)>=(int)sizeof tmp)return 0;
 int fd=mkstemp(tmp);if(fd<0)return 0;FILE *f=fdopen(fd,"wb");
 if(!f){close(fd);unlink(tmp);return 0;}
 int ok=fwrite(data,1,n,f)==n&&!fflush(f)&&!fsync(fd);
 if(fclose(f))ok=0;
 if(ok)ok=!rename(tmp,path);
 if(!ok)unlink(tmp);return ok;
}
static int valid_dots(const unsigned char *d,size_t n){
 if(n>64||memchr(d,0,n))return 0;
 char a[8],b[8],extra;return sscanf((const char*)d,"%7s %7s %c",a,b,&extra)==2&&strlen(a)==7&&strlen(b)==7&&a[0]=='#'&&b[0]=='#'&&strspn(a+1,"0123456789abcdefABCDEF")==6&&strspn(b+1,"0123456789abcdefABCDEF")==6;
}
static int valid_icon_name(const char *n){
 const char *ext=strrchr(n,'.');return safe_name(n)&&ext&&ext>n&&(!strcmp(ext,".png")||!strcmp(ext,".gif"))&&strspn(n,"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_-")==(size_t)(ext-n);
}
static int valid_pack(const char *k,const char *path){
 struct stat st;if(lstat(path,&st)||!S_ISDIR(st.st_mode))return 0;DIR *dir=opendir(path);if(!dir)return 0;
 int count=0,dots=0,ok=1;size_t total=0;unsigned frames=0;struct dirent *ent;
 while((ent=readdir(dir))){
  const char *name=ent->d_name;if(!strcmp(name,".")||!strcmp(name,".."))continue;
  char file[768];if(snprintf(file,sizeof file,"%s/%s",path,name)>=(int)sizeof file){ok=0;break;}
  size_t n=0;unsigned char *d=read_file(file,1024*1024,&n);if(!d){ok=0;break;}
  if(!strcmp(k,"icons")&&!strcmp(name,"dots.txt")){dots=valid_dots(d,n);free(d);if(!dots){ok=0;break;}continue;}
  if(!valid_icon_name(name)||++count>512||(total+=n)>16*1024*1024){free(d);ok=0;break;}
  int w=0,h=0,c=0;int gif=!strcmp(strrchr(name,'.'),".gif");
  if(gif){if(n>=13&&(!memcmp(d,"GIF87a",6)||!memcmp(d,"GIF89a",6))){w=d[6]|d[7]<<8;h=d[8]|d[9]<<8;}}
  else if(n>=8&&!memcmp(d,"\x89PNG\r\n\x1a\n",8))stbi_info_from_memory(d,(int)n,&w,&h,&c);
  if(w<1||h<1||w>1024||h>1024){free(d);ok=0;break;}
  if(!gif){unsigned char *p=stbi_load_from_memory(d,(int)n,&w,&h,&c,4);if(!p)ok=0;stbi_image_free(p);}
  if(!strcmp(k,"charging")){
   int frame=0;for(int i=1;i<=12;i++){char wanted[32];snprintf(wanted,sizeof wanted,"big_charge%d.png",i);if(!strcmp(name,wanted))frame=i;}
   if(!frame||w!=190||h!=190||gif)ok=0;else frames|=1u<<(frame-1);
  }
  free(d);if(!ok)break;
 }
 closedir(dir);return ok&&(!strcmp(k,"charging")?frames==4095u&&count==12:count||dots);
}
static int valid_language(const char *name,const unsigned char *d,size_t n){
 const char *ext=strrchr(name,'.');if(!ext||strcmp(ext,".tsv")||ext-name>31||name[0]<'a'||name[0]>'z'||strspn(name,"abcdefghijklmnopqrstuvwxyz0123456789_-")!=(size_t)(ext-name))return 0;
 return n<=1024*1024&&memchr(d,'\t',n)&&!memchr(d,0,n);
}
static unsigned char *scaled_rgb(const unsigned char *p,int w,int h,int dw,int dh){
 unsigned char *out=malloc((size_t)dw*dh*3);if(!out)return NULL;
 int sw=w,sh=h;if(sw*dh>sh*dw)sw=sh*dw/dh;else sh=sw*dh/dw;if(!sw)sw=1;if(!sh)sh=1;
 for(int y=0;y<dh;y++)for(int x=0;x<dw;x++)memcpy(out+3*(y*dw+x),p+4*((h-sh)/2+y*sh/dh)*w+4*((w-sw)/2+x*sw/dw),3);
 return out;
}
struct jpeg_output{unsigned char *data;size_t size;int fail;};
static void jpeg_append(void *ctx,void *data,int size){
 struct jpeg_output *b=ctx;if(b->fail||size<0||b->size+(size_t)size>512*1024){b->fail=1;return;}
 void *p=realloc(b->data,b->size+(size_t)size);if(!p){b->fail=1;return;}b->data=p;memcpy(b->data+b->size,data,(size_t)size);b->size+=(size_t)size;
}
static int prepare_picture(const char *kind,const unsigned char *p,int w,int h,int save){
 int logo=!strcmp(kind,"boot-logos"),dw=logo?320:375,dh=logo?375:320;
 unsigned char *rgb=NULL;
 if(logo&&w>h){unsigned char *land=scaled_rgb(p,w,h,375,320);rgb=malloc(320*375*3);if(!land||!rgb){free(land);free(rgb);return 0;}
  for(int y=0;y<320;y++)for(int x=0;x<375;x++)memcpy(rgb+3*(x*320+319-y),land+3*(y*375+x),3);free(land);
 }else rgb=scaled_rgb(p,w,h,dw,dh);
 if(!rgb)return 0;unsigned char *data=NULL;size_t size=0;int ok=0;
 if(logo){struct jpeg_output out={0};ok=stbi_write_jpg_to_func(jpeg_append,&out,dw,dh,3,rgb,90)&&!out.fail;data=out.data;size=out.size;}
 else{int n=0;data=stbi_write_png_to_mem(rgb,dw*3,dw,dh,3,&n);size=(size_t)n;ok=data&&n>0&&n<=131072;}
 free(rgb);if(ok&&save){char dir[]=CARD "/prepared";ok=safe_directory(dir)&&write_atomic(logo?CARD "/prepared/boot-logo.jpg":CARD "/prepared/backdrop.png",data,size);}free(data);return ok;
}
static int validate_asset(const char *kind,const char *name,const char *path,int prepare){
 if(!known_kind(kind)||!safe_name(name))return 0;
 if(pack_kind(kind))return valid_pack(kind,path);
 size_t n=0;unsigned char *d=read_file(path,LIMIT,&n);if(!d)return 0;
 const char *ext=strrchr(name,'.');int ok=0;
 if(!strcmp(kind,"fonts")||!strcmp(kind,"cjk-fonts"))ok=ext&&!strcasecmp(ext,".ttf")&&valid_font(d,n);
 else if(!strcmp(kind,"lang"))ok=valid_language(name,d,n);
 else if(ext&&(!strcasecmp(ext,".png")||!strcasecmp(ext,".jpg")||!strcasecmp(ext,".jpeg"))){
  int w,h,c;if(stbi_info_from_memory(d,(int)n,&w,&h,&c)&&w>0&&h>0&&w<=4096&&h<=4096&&(uint64_t)w*h<=2097152){
   unsigned char *p=stbi_load_from_memory(d,(int)n,&w,&h,&c,4);ok=p!=NULL;
   if(ok&&(!strcmp(kind,"boot-logos")||!strcmp(kind,"backdrops")))ok=prepare_picture(kind,p,w,h,prepare);
   stbi_image_free(p);
  }
 }
 free(d);return ok;
}
static int select_asset(const char *k,const char *n){
 if(!known_kind(k)||!safe_directory(CARD))return 0;
 char path[512],dir[512];snprintf(dir,sizeof dir,CARD "/%s",k);if(!safe_directory(dir))return 0;
 if(*n){if(!safe_name(n))return 0;snprintf(path,sizeof path,CARD "/%s/%s",k,n);if(!validate_asset(k,n,path,1))return 0;}
 snprintf(path,sizeof path,CARD "/active_%s.txt",k);
 char data[128];int len=snprintf(data,sizeof data,"%s\n",n);return len>0&&len<(int)sizeof data&&write_atomic(path,data,(size_t)len);
}
static int import_legacy(void){
 const char *base="/mnt/mmc/.customizer";struct stat st;
 if(lstat(base,&st))return errno==ENOENT;if(!S_ISDIR(st.st_mode)||!safe_directory(CARD))return 0;
 int ok=1;
 for(int i=0;i<2;i++){
  const char *k=custom_kinds[i];char source[512],dest[512],from[512],to[512];
  snprintf(source,sizeof source,"%s/%s",base,k);if(lstat(source,&st)){if(errno!=ENOENT)ok=0;continue;}
  if(!S_ISDIR(st.st_mode)){ok=0;continue;}
  snprintf(dest,sizeof dest,CARD "/%s",k);if(!safe_directory(dest)){ok=0;continue;}
  DIR *dir=opendir(source);if(!dir){ok=0;continue;}struct dirent *ent;
  while((ent=readdir(dir))){
   const char *n=ent->d_name;if(!safe_name(n))continue;
   const char *ext=strrchr(n,'.');if(!ext||(i==0?strcasecmp(ext,".ttf"):strcasecmp(ext,".png")&&strcasecmp(ext,".jpg")&&strcasecmp(ext,".jpeg")))continue;
   snprintf(from,sizeof from,"%s/%s",source,n);snprintf(to,sizeof to,"%s/%s",dest,n);
   if(!lstat(to,&st)){size_t a=0,b=0;unsigned char *x=read_file(from,LIMIT,&a),*y=read_file(to,LIMIT,&b);if(!x||!y||a!=b||memcmp(x,y,a))ok=0;free(x);free(y);continue;}
   if(errno!=ENOENT||!validate_asset(k,n,from,0)){ok=0;continue;}
   size_t nbytes=0;unsigned char *d=read_file(from,LIMIT,&nbytes);if(!d||!write_atomic(to,d,nbytes))ok=0;free(d);
  }closedir(dir);
  snprintf(to,sizeof to,CARD "/active_%s.txt",k);if(!lstat(to,&st))continue;if(errno!=ENOENT){ok=0;continue;}
  snprintf(from,sizeof from,"%s/%s",base,i?"active_bg.txt":"active_font.txt");size_t len=0;unsigned char *name=read_file(from,256,&len);if(!name){if(errno!=ENOENT)ok=0;continue;}
  while(len&&(name[len-1]=='\r'||name[len-1]=='\n'))name[--len]=0;
  if(len&&strlen((char*)name)==len&&safe_name((char*)name)){
   snprintf(from,sizeof from,"%s/%s",source,name);snprintf(to,sizeof to,"%s/%s",dest,name);
   size_t a=0,b=0;unsigned char *x=read_file(from,LIMIT,&a),*y=read_file(to,LIMIT,&b);
   if(!x||!y||a!=b||memcmp(x,y,a)||!select_asset(k,(char*)name))ok=0;free(x);free(y);
  }else if(len)ok=0;
  free(name);
 }
 return ok;
}
