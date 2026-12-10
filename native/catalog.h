#ifndef TOOLBOX_CATALOG_H
#define TOOLBOX_CATALOG_H
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <strings.h>
#include <ctype.h>
struct pack { char id[65], title[121], version[65], digest[65], tag[65]; int count, bytes; };
static int token_ok(const char *s) {
    if (!isalnum((unsigned char)*s) || strlen(s)>64 || strstr(s,"..")) return 0;
    return strspn(s,"abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._-")==strlen(s);
}
static int number_ok(const char *s,int max,int *out) {
    if (!*s || strspn(s,"0123456789")!=strlen(s)) return 0;
    long n=strtol(s,NULL,10);
    if(n<=0||n>max)return 0;
    *out=(int)n;return 1;
}
/* The output is usable only after the complete catalog has passed validation. */
static int catalog_read(FILE *f,struct pack out[64]) {
    char line[768]; size_t total=0; int count=0,version=0;
    while(fgets(line,sizeof(line),f)){
        size_t n=strlen(line);
        total+=n;
        if(total>65536 || (!strchr(line,'\n')&&!feof(f)))return -1;
        line[strcspn(line,"\r\n")]=0;
        if(!version){
            if(!strcmp(line,"AMBIENT-PACKS-2"))version=2;
            else if(!strcmp(line,"AMBIENT-PACKS-1"))version=1;
            else return -1;
            continue;
        }
        if(!line[0]||line[0]=='#')continue;
        if(count>=64)return -1;
        char *fields[7], *tail=line;
        for(int i=0;i<7;i++){fields[i]=strsep(&tail,"\t");if(!fields[i])return -1;}
        struct pack *p=out+count;
        if(tail||!token_ok(fields[0])||!token_ok(fields[2])||!token_ok(fields[6])||
           !fields[1][0]||strlen(fields[1])>120||strlen(fields[5])!=64||
           strspn(fields[5],"0123456789abcdef")!=64||
           !number_ok(fields[3],version==2?40:24,&p->count)||
           !number_ok(fields[4],version==2?16777216:8388608,&p->bytes)||
           (!strncmp(fields[2],"2-",2))!=(version==2))return -1;
        for(int i=0;i<count;i++)if(!strcasecmp(out[i].id,fields[0]))return -1;
        strcpy(p->id,fields[0]);strcpy(p->title,fields[1]);strcpy(p->version,fields[2]);
        strcpy(p->digest,fields[5]);strcpy(p->tag,fields[6]);count++;
    }
    return ferror(f)||!version?-1:count;
}
#endif
