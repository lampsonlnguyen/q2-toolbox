#define FAV_FILE PACKDIR "/.favorites.tsv"
#define LOCK_DIR CARD_ROOT "/lockscreenimage"
static int favorite_toggle(const char *key){
 char (*rows)[132]=calloc(FAV_MAX,sizeof *rows);if(!rows)return 0;
 int n=read_favorites(FAV_FILE,rows),ok=0;if(n<0)goto done;
 int i=favorite_has(rows,n,key);
 if(i>=0){memmove(rows+i,rows+i+1,(size_t)(n-i-1)*sizeof *rows);n--;}
 else{if(n>=FAV_MAX)goto done;strcpy(rows[n++],key);}
 char *data=malloc((size_t)n*132+1);if(!data)goto done;
 size_t used=0;for(int j=0;j<n;j++)used+=(size_t)sprintf(data+used,"%s\n",rows[j]);
 ok=write_boot_file(FAV_FILE,(unsigned char*)data,used);free(data);
done: free(rows);return ok;
}
static void hex12(const unsigned char *data,size_t size,char out[25]){
 unsigned char hash[32];SHA256(data,size,hash);for(int i=0;i<12;i++)snprintf(out+2*i,3,"%02x",hash[i]);
}
static int image_name(const char *name){
 const char *ext=strrchr(name,'.');return ext&&(!strcasecmp(ext,".png")||!strcasecmp(ext,".jpg")||!strcasecmp(ext,".jpeg"));
}
static int lock_toggle(const char *key,int fd,int width){
 char keyhash[25],prefix[40],path[512];hex12((const unsigned char*)key,strlen(key),keyhash);snprintf(prefix,sizeof prefix,"q2wall-%s-",keyhash);
 if(!directory(LOCK_DIR))return 0;
 DIR *dir=opendir(LOCK_DIR);if(!dir)return 0;struct dirent *ent;int count=0,removed=0;
 while((ent=readdir(dir))){
  if(!image_name(ent->d_name))continue;struct stat st;
  if(fstatat(dirfd(dir),ent->d_name,&st,AT_SYMLINK_NOFOLLOW)||S_ISDIR(st.st_mode))continue;count++;
  const char *name=ent->d_name;size_t pre=strlen(prefix);
  if(!S_ISREG(st.st_mode)||st.st_size<=0||st.st_size>=1000000||strncmp(name,prefix,pre)||strlen(name)!=pre+24+4||strcmp(name+pre+24,".png"))continue;
  int old=openat(dirfd(dir),name,O_RDONLY|O_NOFOLLOW|O_NONBLOCK);if(old<0)continue;
  FILE *f=fdopen(old,"rb");if(!f){close(old);continue;}
  unsigned char *bytes=malloc((size_t)st.st_size);if(!bytes){fclose(f);continue;}
  size_t n=fread(bytes,1,(size_t)st.st_size,f);fclose(f);char hash[25];hex12(bytes,n,hash);free(bytes);
  if(n==(size_t)st.st_size&&!strncmp(name+pre,hash,24)){removed=!unlinkat(dirfd(dir),name,0);if(removed)break;}
 }
 closedir(dir);if(removed)return 1;if(count>=5)return 0;
 unsigned char *raw=malloc(375*320*width),*rgb=malloc(375*320*3);if(!raw||!rgb){free(raw);free(rgb);return 0;}
 size_t got=0,total=375*320*width;while(got<total){ssize_t n=read(fd,raw+got,total-got);if(n<=0)break;got+=(size_t)n;}
 if(got!=total){free(raw);free(rgb);return 0;}
 for(int i=0;i<375*320;i++){
  if(width==4)memcpy(rgb+3*i,raw+4*i,3);else{unsigned v=raw[2*i]|(unsigned)raw[2*i+1]<<8;rgb[3*i]=(v>>11)*255/31;rgb[3*i+1]=((v>>5)&63)*255/63;rgb[3*i+2]=(v&31)*255/31;}
 }
 free(raw);int size=0;unsigned char *png=stbi_write_png_to_mem(rgb,375*3,375,320,3,&size);free(rgb);
 if(!png||size<=0||size>=1000000){free(png);return 0;}
 char hash[25];hex12(png,(size_t)size,hash);snprintf(path,sizeof path,LOCK_DIR "/%s%s.png",prefix,hash);
 int out=open(path,O_WRONLY|O_CREAT|O_EXCL|O_NOFOLLOW,0644),ok=0;
 if(out>=0){FILE *f=fdopen(out,"wb");if(f){ok=fwrite(png,1,(size_t)size,f)==(size_t)size&&!fflush(f)&&!fsync(out);if(fclose(f))ok=0;}else close(out);if(!ok)unlink(path);}
 free(png);return ok;
}
static int wall_action(const char *mode,const char *collection,const char *file){
 if(!collection_name(collection))return 0;int root=open(PACKDIR,O_RDONLY|O_DIRECTORY|O_NOFOLLOW);if(root<0)return 0;
 int dir=openat(root,collection,O_RDONLY|O_DIRECTORY|O_NOFOLLOW);close(root);if(dir<0)return 0;
 struct pack p;char id[65],key[132];int ok=0;
 if(pack_marker(dir,collection,&p)&&wall_id(&p,file,id)){
  int fd=openat(dir,file,O_RDONLY|O_NOFOLLOW|O_NONBLOCK);if(fd>=0){
   struct stat st;int width=wall_width(&p);
   if(!fstat(fd,&st)&&S_ISREG(st.st_mode)&&st.st_size==375*320*width){
    snprintf(key,sizeof key,"%s/%s",p.id,id);
    ok=!strcmp(mode,"favorite")?favorite_toggle(key):lock_toggle(key,fd,width);
   }close(fd);
  }
 }close(dir);return ok;
}
static int remove_collection(const char *name){
 if(!collection_name(name))return 0;
 int root=open(PACKDIR,O_RDONLY|O_DIRECTORY|O_NOFOLLOW);if(root<0)return 0;
 int fd=openat(root,name,O_RDONLY|O_DIRECTORY|O_NOFOLLOW);if(fd<0){close(root);return 0;}
 struct pack p;if(!pack_marker(fd,name,&p)){close(fd);close(root);return 0;}
 DIR *d=fdopendir(fd);if(!d){close(fd);close(root);return 0;}
 char names[40][160];int n=0,ok=1;struct dirent *ent;
 while((ent=readdir(d))){
  const char *file=ent->d_name;if(!strcmp(file,".")||!strcmp(file,"..")||!strcmp(file,".pack"))continue;
  struct stat st;char id[65];
  if(n>=40||!wall_id(&p,file,id)||fstatat(fd,file,&st,AT_SYMLINK_NOFOLLOW)||!S_ISREG(st.st_mode)||st.st_size!=375*320*wall_width(&p)){ok=0;break;}
  strcpy(names[n++],file);
 }
 if(n!=p.count)ok=0;
 char stage[]=PACKDIR "/.retired-XXXXXX";char target[512];
 if(ok&&mkdtemp(stage)){
  snprintf(target,sizeof target,"%s/pack",stage);char source[512];snprintf(source,sizeof source,PACKDIR "/%s",name);
  if(rename(source,target))ok=0;
  else{for(int i=0;i<n;i++)if(unlinkat(fd,names[i],0))ok=0;if(unlinkat(fd,".pack",0))ok=0;if(rmdir(target))ok=0;}
  rmdir(stage);
 }else ok=0;
 closedir(d);close(root);return ok;
}
