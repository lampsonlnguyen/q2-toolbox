package main

import (
 "bytes"
 "encoding/json"
 "errors"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "syscall"
)

// FAT card files use content ownership, not Unix mode bits. The receipt is
// kept in Toolbox's own directory and published before changing the asset.
type cardPictureReceipt struct {
 Version int
 Original []byte
 OriginalHash, Current string
 Pending *string
 Restoring bool
}
func pictureHash(b []byte)string{if b==nil{return ""};return digestBytes(b)}
func validPictureHash(h string)bool{return h==""||digestRE.MatchString(h)}
func optionalPicture(path string,limit int)([]byte,error){
 b,e:=customRead(path,limit);if os.IsNotExist(e){return nil,nil};return b,e
}
func loadCardPictureReceipt(path string,limit int)(cardPictureReceipt,bool,error){
 var r cardPictureReceipt
 b,e:=customRead(path,2*limit+4096);if os.IsNotExist(e){return r,false,nil};if e!=nil{return r,false,e}
 if e=json.Unmarshal(b,&r);e!=nil{return r,false,e}
 if r.Version!=1||len(r.Original)>limit||r.OriginalHash!=pictureHash(r.Original)||!validPictureHash(r.Current)||r.Pending!=nil&&!validPictureHash(*r.Pending)||r.Restoring&&r.Pending==nil{return r,false,errors.New("Invalid card picture receipt")}
 return r,true,nil
}
func writeCardPicture(path string,b []byte)error{
 f,e:=os.CreateTemp(filepath.Dir(path),".toolbox-picture-");if e!=nil{return e};defer os.Remove(f.Name())
 if _,e=f.Write(b);e==nil{e=f.Sync()};ce:=f.Close();if e==nil{e=ce};if e!=nil{return e}
 if e=os.Rename(f.Name(),path);e!=nil{return e};return syncDir(filepath.Dir(path))
}
func writeCardPictureReceipt(path string,r cardPictureReceipt)error{b,e:=json.Marshal(r);if e!=nil{return e};return writeCardPicture(path,b)}
type cardPicturePlan struct{ target, receipt string; limit int; data []byte }
func preflightCardPicture(p cardPicturePlan)(cardPictureReceipt,bool,[]byte,error){
 var zero cardPictureReceipt
 b,e:=optionalPicture(p.target,p.limit);if e!=nil{return zero,false,nil,e}
 r,exists,e:=loadCardPictureReceipt(p.receipt,p.limit);if e!=nil{return r,false,nil,e}
 if exists&&pictureHash(b)!=r.Current&&(r.Pending==nil||pictureHash(b)!=*r.Pending){return r,false,nil,errors.New("Native card picture changed outside Toolbox")}
 return r,exists,b,nil
}
func applyCardPicture(p cardPicturePlan)error{
 if p.data!=nil&&(len(p.data)==0||len(p.data)>p.limit){return errors.New("Invalid native picture size")}
 r,exists,actual,e:=preflightCardPicture(p);if e!=nil{return e}
 hash:=pictureHash(actual)
 if exists&&r.Pending!=nil{
  if hash==*r.Pending{
   if r.Restoring{if e=durableRemove(p.receipt);e!=nil{return e};exists=false}else{r.Current=hash}
  }
  if exists{r.Pending=nil;r.Restoring=false;if e=writeCardPictureReceipt(p.receipt,r);e!=nil{return e}}
 }
 if !exists{
  if p.data==nil||hash==pictureHash(p.data){return nil}
  r=cardPictureReceipt{Version:1,Original:actual,OriginalHash:hash,Current:hash}
 }
 desired:=p.data
 if desired==nil{desired=r.Original;r.Restoring=true}
 next:=pictureHash(desired)
 if !r.Restoring&&next==hash{return nil}
 r.Pending=&next
 if e=writeCardPictureReceipt(p.receipt,r);e!=nil{return e}
 now,e:=optionalPicture(p.target,p.limit);if e!=nil{return e};if pictureHash(now)!=hash{return errors.New("Native card picture changed during apply")}
 if desired==nil{e=durableRemove(p.target)}else{e=writeCardPicture(p.target,desired)};if e!=nil{return e}
 now,e=optionalPicture(p.target,p.limit);if e!=nil{return e};if pictureHash(now)!=next{return errors.New("Native card picture verification failed")}
 if r.Restoring{return durableRemove(p.receipt)}
 r.Current=next;r.Pending=nil;return writeCardPictureReceipt(p.receipt,r)
}

func nativePictureDirs(root string,create bool,parts ...string)(string,error){
 p:=root
 st,e:=os.Lstat(p);if e!=nil{return "",e};if !st.IsDir(){return "",errors.New("Unsafe card root")}
 for _,part:=range parts{
  if part==""||part=="."||part==".."||strings.ContainsAny(part,"/\\\x00"){return "",errors.New("Unsafe picture directory")}
  p=filepath.Join(p,part)
  if create{if e=safeDir(p);e!=nil{return "",e}}
  st,e=os.Lstat(p);if e!=nil{return "",e};if !st.IsDir(){return "",errors.New("Unsafe picture directory")}
 }
 return p,nil
}
func desiredPicture(root string,k customKind)(bool,string,[]byte,error){
 if _,e:=os.Lstat(selectionPath(root,k));os.IsNotExist(e){return false,"",nil,nil}else if e!=nil{return false,"",nil,e}
 n,e:=selected(root,k);if e!=nil||n==""{return true,n,nil,e}
 b,e:=readCustomAsset(root,k,n);if e!=nil{return true,n,nil,e}
 data,e:=validateCustomBytes(k,n,b);return true,n,data,e
}
type nativePicturesPlan struct{
 logo,backdrop *cardPicturePlan
 logoName,backdropName,themeID string
}
const backdropNativeName="q2pod-theme.pick.backdrop.png"
func themePictureID(s string)bool{
 if len(s)<1||len(s)>15{return false}
 for _,c:=range s{if !(c>='a'&&c<='z'||c>='0'&&c<='9'||c=='-'||c=='_'){return false}}
 return s[0]!='-'&&s[0]!='_'
}
func activePictureTheme(root,dataDir string)(string,string,error){
 cfg:=iniSection(filepath.Join(dataDir,"config.ini"),"IPOD")
 id:=cfg["THEME_ID"];if !themePictureID(id){return "","",errors.New("Select an installed native theme first")}
 dir,e:=nativePictureDirs(root,false,"Q2Pod","themes",id);if e!=nil{return "","",fmt.Errorf("Installed theme unavailable: %w",e)}
 a,e:=customRead(filepath.Join(dir,"theme.txt"),16384);if e!=nil{return "","",e}
 b,e:=customRead(filepath.Join(dataDir,"q2pod-theme.pick"),16384);if e!=nil{return "","",errors.New("No active installed theme; select it in Appearance")}
 if !bytes.Equal(a,b){return "","",errors.New("Theme files differ; reselect the installed theme first")}
 lines:=strings.Split(strings.ReplaceAll(strings.TrimPrefix(string(a),"\xef\xbb\xbf"),"\r\n","\n"),"\n")
 if len(lines)<4||lines[0]!="q2theme 1"||strings.TrimSpace(lines[len(lines)-2])!="end"||lines[len(lines)-1]!=""||bytes.Contains(a,[]byte{0}){return "","",errors.New("Invalid installed theme")}
 base,name:="",""
 for _,l:=range lines{if v,ok:=strings.CutPrefix(l,"base ");ok{base=strings.ToLower(strings.TrimSpace(v))};if v,ok:=strings.CutPrefix(l,"name ");ok{name=strings.TrimSpace(v)}}
 // Confirmed existing native bases; additional bases require firmware verification.
 if name==""||!(base=="minimal"&&cfg["THEME"]=="0"||base=="modern"&&cfg["THEME"]=="2"||base=="compact"&&cfg["THEME"]=="4"){return "","",errors.New("Backdrop requires an active Minimal, Modern or Compact installed theme")}
 return id,dir,nil
}
func backdropScope(dataDir string)string{return filepath.Join(dataDir,".q2-toolbox-backups","backdrop-theme")}
func prepareNativePictures(root,dataDir string)(nativePicturesPlan,error){return prepareNativePicturesScoped(root,dataDir,true)}
// The production apply path no longer activates list backgrounds. Retain the legacy recovery code and receipts.
func prepareNativePicturesScoped(root,dataDir string,includeBackdrop bool)(nativePicturesPlan,error){
 var p nativePicturesPlan
 logo,ln,lb,e:=desiredPicture(root,customLogo);if e!=nil{return p,e}
 var back bool;var bn string;var bb []byte
 if includeBackdrop{back,bn,bb,e=desiredPicture(root,customBackdrop);if e!=nil{return p,e}}
 p.logoName,p.backdropName=ln,bn
 if logo{
  receipt:=filepath.Join(customBase(root),"native-logo.json")
  // Stock with no ownership must not create folders or remove a user logo.
  _,owned,e:=loadCardPictureReceipt(receipt,512<<10);if e!=nil{return p,e}
  if lb!=nil||owned{
   dir,e:=nativePictureDirs(root,lb!=nil,"Q2Pod","boot");if e!=nil{return p,e}
   q:=cardPicturePlan{filepath.Join(dir,"boot-logo.jpg"),receipt,512<<10,lb}
   if _,_,_,e=preflightCardPicture(q);e!=nil{return p,e};p.logo=&q
  }
 }
 if back{
  backupDir:=filepath.Dir(backdropScope(dataDir));if st,e:=os.Lstat(backupDir);e==nil{if !st.IsDir()||st.Mode().Perm()!=0700{return p,errors.New("Unsafe internal backup directory")}}else if !os.IsNotExist(e){return p,e}
  scope,e:=optionalPicture(backdropScope(dataDir),32);if e!=nil{return p,e}
  if bb!=nil||scope!=nil{
   id,dir,e:=activePictureTheme(root,dataDir);if e!=nil{return p,e}
   if scope!=nil&&string(scope)!=id{return p,fmt.Errorf("Reselect theme %s before changing Toolbox backdrop",string(scope))}
   q:=cardPicturePlan{filepath.Join(dir,"backdrop.png"),filepath.Join(customBase(root),"native-backdrop-"+id+".json"),128<<10,bb}
   cr,owned,cardBytes,e:=preflightCardPicture(q);if e!=nil{return p,e}
   internal,actual,e:=readPersistent(filepath.Join(dataDir,backdropNativeName),128<<10);if e!=nil{return p,e}
   receipt:=filepath.Join(dataDir,".q2-toolbox-backups",backdropNativeName+".json")
   pr,e:=loadReceipt(receipt,128<<10);flashOwned:=e==nil;if e!=nil&&!os.IsNotExist(e){return p,e}
   if flashOwned&&scope==nil{return p,errors.New("Backdrop backup has no theme ownership")}
   if flashOwned&&actual!=pr.Current&&(pr.Pending==nil||actual!=*pr.Pending){return p,errors.New("Native backdrop changed outside Toolbox")}
   if !owned&&!flashOwned&&!bytes.Equal(cardBytes,internal){return p,errors.New("Card and internal backdrop differ; reselect theme first")}
   // If interrupted after internal commit but before card commit, the
   // card must still hold the original (or the same new) content.
   if flashOwned&&!owned&&!bytes.Equal(cardBytes,pr.OriginalBytes)&&!bytes.Equal(cardBytes,internal){return p,errors.New("Backdrop card changed during interrupted apply")}
   if owned&&scope==nil{return p,errors.New("Card backdrop receipt has no matching internal scope")}
   if owned&&!flashOwned&&!bytes.Equal(internal,cr.Original)&&!bytes.Equal(internal,cardBytes){return p,errors.New("Backdrop restore conflict")}
   var fs syscall.Statfs_t;if e=syscall.Statfs(dataDir,&fs);e!=nil{return p,e}
   if uint64(fs.Bavail)*uint64(fs.Bsize)<3<<20{return p,errors.New("Not enough internal space for native backdrop")}
   p.backdrop=&q;p.themeID=id
  }
 }
 return p,nil
}
func applyNativeBackdrop(root,dataDir string,p nativePicturesPlan)error{
 if p.backdrop==nil{return nil}
 id,_,e:=activePictureTheme(root,dataDir);if e!=nil{return e};if id!=p.themeID{return errors.New("Active theme changed during apply")}
 scope:=backdropScope(dataDir)
 if _,_,_,e=persistentPaths(dataDir,backdropNativeName);e!=nil{return e}
 old,e:=optionalPicture(scope,32);if e!=nil{return e}
 if old!=nil&&string(old)!=id{return errors.New("Backdrop belongs to another theme")}
 if old==nil{if e=durableFile(scope,[]byte(id),0600);e!=nil{return e}}
 // Internal receipt is committed first, then the card source. A failure
 // keeps the ownership scope and pending status for a safe retry.
 if e=changePersistent(dataDir,backdropNativeName,p.backdrop.data);e!=nil{return e}
 if e=applyCardPicture(*p.backdrop);e!=nil{return e}
 if p.backdrop.data==nil{return durableRemove(scope)}
 return nil
}
