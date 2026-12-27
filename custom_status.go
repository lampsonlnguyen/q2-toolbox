package main

import (
 "encoding/json"
 "errors"
 "path/filepath"
 "os"
 "syscall"
 "time"
)

type customizationStatus struct {
 Version int
 Phase string
 Desired map[customKind]string
 LastApplied map[customKind]string
 CJKSize int64 `json:",omitempty"`
 Error string
 Updated string
}
// fontSizeKey is Font Size's place in the status' maps; its choice is kept apart (font_scale.go).
const fontSizeKey=customKind("font-size")
var appliedKinds=[]customKind{customFont,customCJK,customBG,customCover,customLogo,customDots}
// pendingKinds are the selections an apply would change.
func pendingKinds(root string,s customizationStatus)(ks []customKind){
 base:=appliedAs(s)
 for _,k:=range appliedKinds{if n,e:=selected(root,k);e==nil&&customApplicable(k)&&n!=base[k]{ks=append(ks,k)}}
 if id,e:=selectedFontScale(root);e==nil&&id!=base[fontSizeKey]{ks=append(ks,fontSizeKey)}
 if v,e:=themeFontsSetting(root);e==nil&&v!=base[themeFontsKey]{ks=append(ks,themeFontsKey)};return ks
}
// appliedAs is what the last apply left: all it was asked for when it ended applied (LastApplied
// skips a Stock CJK font or boot logo), else what it got to.
func appliedAs(s customizationStatus)map[customKind]string{if s.Phase=="applied"&&s.Desired!=nil{return s.Desired};return s.LastApplied}
func customStatusPath(root string)string{return filepath.Join(customBase(root),"apply-status.json")}
func readCustomStatus(root string)customizationStatus{
 var s customizationStatus
 b,e:=customRead(customStatusPath(root),32768);if e!=nil||json.Unmarshal(b,&s)!=nil||s.Version!=1{return customizationStatus{Version:1}}
 return s
}
func writeCustomStatus(root string,s customizationStatus)error{
 s.Version=1;s.Updated=time.Now().UTC().Format(time.RFC3339)
 b,e:=json.Marshal(s);if e!=nil{return e};return atomicFile(customStatusPath(root),b)
}
func applyCustomizations(root string)error{
 if e:=initCustom(root);e!=nil{return e}
 s:=readCustomStatus(root)
 s.Desired=map[customKind]string{}
 fail:=func(err error)error{
  s.Phase="failed";s.Error=err.Error();if len(s.Error)>1024{s.Error=s.Error[:1024]}
  return errors.Join(err,markCustomPending(root),writeCustomStatus(root,s))
 }
 if e:=safeDir(customTmp);e!=nil{return fail(e)}
 if e:=os.Chmod(customTmp,0700);e!=nil{return fail(e)}
 lock,e:=lockCustomEngine(customTmp);if e!=nil{return fail(e)};defer lock.Close()
 ops:=linuxOverlay{}
 if e:=recoverOverlay(customTmp,ops);e!=nil{return fail(e)}
 if e:=detachCustomizer(ops);e!=nil{return fail(e)}
 for _,k:=range appliedKinds{n,e:=selected(root,k);if e!=nil{return fail(e)};s.Desired[k]=n}
 p,e:=buildOverlayPlan(root,customTmp,ops);if e!=nil{return fail(e)}
 s.Desired[fontSizeKey]=p.desired[fontSizeKey];s.Desired[themeFontsKey]=p.desired[themeFontsKey]
 // Fast-path persistent CJK font on clean boot: skip re-reading/hashing 20-30 MB of TTFs
 // when the CJK file is already applied and unchanged.
 skipCJK:=!customPending(root)&&s.Phase=="applied"&&s.LastApplied!=nil&&s.LastApplied[customCJK]==s.Desired[customCJK]
 if skipCJK&&s.Desired[customCJK]!=""{if st,se:=os.Lstat(filepath.Join("/mnt/data",cjkFile(root)));se!=nil||!st.Mode().IsRegular()||st.Size()<12||(s.CJKSize>0&&st.Size()!=s.CJKSize){skipCJK=false}}
 var cjk cjkPlan;var cjkErr error
 if !skipCJK{cjk,cjkErr=prepareCJK(root,"/mnt/data")}
 pictures,e:=prepareNativePicturesScoped(root,"/mnt/data",false);if e!=nil{return fail(e)}
 s.Phase="prepared";s.Error=""
 if e=writeCustomStatus(root,s);e!=nil{return fail(e)}
 if e=executeOverlay(customTmp,p,ops);e!=nil{return fail(e)}
 // Temporary overlays committed; report them even if a persistent write fails.
 if s.LastApplied==nil{s.LastApplied=map[customKind]string{}}
 for k,n:=range p.desired{s.LastApplied[k]=n}
 if pictures.logo!=nil{if e=applyCardPicture(*pictures.logo);e!=nil{return fail(e)}}
 // The native logo source is published, not a claim the splash has already changed.
 if pictures.logo!=nil{s.LastApplied[customLogo]=pictures.logoName}
 // Last, so a CJK font that can't be applied holds nothing else back (#11).
 if !skipCJK&&cjkErr==nil{cjkErr=applyCJK(root,"/mnt/data",cjk)}
 if cjkErr!=nil{return fail(cjkErr)}
 if cjk.selected{s.LastApplied[customCJK]=cjk.name;if cjk.name==""{s.CJKSize=0}else{s.CJKSize=int64(len(cjk.data))}}
 // Removed persistent backdrop feature: leave existing user files and receipts untouched.
 delete(s.LastApplied,customIcons)
 s.Phase="applied"
 if e=writeCustomStatus(root,s);e!=nil{return fail(e)};return nil
}

// Only one privileged apply transaction may own the shared staging area.
func lockCustomEngine(dir string)(*os.File,error){
 f,e:=os.OpenFile(filepath.Join(dir,"apply.lock"),os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW,0600);if e!=nil{return nil,e}
 st,e:=f.Stat();if e!=nil||!st.Mode().IsRegular(){f.Close();return nil,errors.New("invalid engine lock")}
 if e=syscall.Flock(int(f.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);e!=nil{f.Close();return nil,errors.New("another customization transaction is running")};return f,nil
}
