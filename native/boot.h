#ifndef TOOLBOX_BOOT_H
#define TOOLBOX_BOOT_H
#include <stddef.h>
#include <string.h>
#define BOOT_MAX (512u*1024)
static unsigned boot_le16(const unsigned char *b){return b[0]|(unsigned)b[1]<<8;}
static int boot_validate(const unsigned char *b,size_t n){
 if(n<14||n>BOOT_MAX||(memcmp(b,"GIF87a",6)&&memcmp(b,"GIF89a",6))||boot_le16(b+6)!=375||boot_le16(b+8)!=320)return 0;
 size_t i=13;if(b[10]&128)i+=3u<<((b[10]&7)+1);
 unsigned frames=0,delay=10,total=0;
 while(i<n){
  unsigned marker=b[i];
  if(marker==0x3b)return frames&&i==n-1;
  if(marker==0x21){
   if(n-i<3)return 0;
   if(b[i+1]==0xf9){if(n-i<8||b[i+2]!=4)return 0;delay=boot_le16(b+i+4);if(delay<2)delay=10;}
   i+=2;
  }else if(marker==0x2c){
   if(n-i<10)return 0;
   unsigned x=boot_le16(b+i+1),y=boot_le16(b+i+3),w=boot_le16(b+i+5),h=boot_le16(b+i+7);
   if(!w||!h||x+w>375||y+h>320||delay<6||++frames>46||(total+=delay)>300)return 0;
   delay=10;unsigned flags=b[i+9];i+=10;if(flags&128)i+=3u<<((flags&7)+1);i++;
  }else return 0;
  for(;;){if(i>=n)return 0;unsigned size=b[i++];if(!size)break;if(size>n-i)return 0;i+=size;}
 }
 return 0;
}
struct boot_entry{char file[96],title[81],digest[65];};
static int boot_filename(const char *name){
 size_t n=strlen(name);return n>4&&n<96&&name[0]!='.'&&!strstr(name,"..")&&strspn(name,"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789._-")==n&&!strcmp(name+n-4,".gif");
}
static int boot_catalog(FILE *f,struct boot_entry out[64]){
 char line[512];int count=0;size_t total=0;
 while(fgets(line,sizeof line,f)){
  size_t n=strlen(line);total+=n;if(total>65536||(!strchr(line,'\n')&&!feof(f)))return -1;
  line[strcspn(line,"\r\n")]=0;if(!*line||*line=='#')continue;
  char *title=strchr(line,'\t');if(!title)return -1;*title++=0;char *digest=strchr(title,'\t');if(!digest)return -1;*digest++=0;
  if(count>=64||!boot_filename(line)||!*title||strlen(title)>80||strlen(digest)!=64||strspn(digest,"0123456789abcdef")!=64)return -1;
  for(int i=0;i<count;i++)if(!strcasecmp(out[i].file,line))return -1;
  strcpy(out[count].file,line);strcpy(out[count].title,title);strcpy(out[count++].digest,digest);
 }
 return ferror(f)?-1:count;
}
#endif
