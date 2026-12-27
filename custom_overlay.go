package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "errors"
 "fmt"
 "image/png"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "syscall"
)

// Only registered destinations can be touched. The source basename is derived
// from the target, never from a journal path supplied by the card.
type overlayTarget struct { key, dst string; limit int }
func overlayTargets() []overlayTarget {
 out:=[]overlayTarget{{"font.ttf",fontTarget,fontAssetLimit},{"np.png",bgTarget,4*1024*1024},{"playing_page.bin",pageTarget,262144}}
 out=append(out,themeFontTargets...)
 for _,c:=range coverSizes {out=append(out,overlayTarget{"cover-"+c.name+".png",filepath.Join(coverTargetDir,c.name+".png"),1024*1024})}
 return out
}
func overlayByKey(key string)(overlayTarget,bool){
 for _,t:=range overlayTargets(){if t.key==key{return t,true}}
 for _,t:=range extraPageTargets(){if t.key==key{return t,true}}
 // Reserved for the pack planner; do not accept paths, or permit a pack
 // to replace a dedicated background, cover, or charging target.
 if strings.HasPrefix(key,"pack-"){
  n:=strings.TrimPrefix(key,"pack-")
  if len(n)<=120&&assetNameRE.MatchString(n)&&!reservedImage(n){return overlayTarget{key,filepath.Join(coverTargetDir,n),1024*1024},true}
 }
 if strings.HasPrefix(key,"charge-"){
  n:=strings.TrimPrefix(key,"charge-")
  for i:=1;i<=12;i++{if n==fmt.Sprintf("big_charge%d.png",i){return overlayTarget{key,filepath.Join(coverTargetDir,n),1024*1024},true}}
 }
 return overlayTarget{},false
}
func reservedImage(n string)bool{
 if n==filepath.Base(bgTarget){return true}
 for _,c:=range coverSizes{if n==c.name+".png"{return true}}
 for i:=1;i<=12;i++{if n==fmt.Sprintf("big_charge%d.png",i){return true}}
 return false
}
type overlayChange struct { key string; data []byte }
type overlayPlan struct { changes []overlayChange; desired map[customKind]string }
func (p *overlayPlan) add(key string,data []byte)error{
 t,ok:=overlayByKey(key);if !ok{return fmt.Errorf("unregistered overlay %s",key)}
 if data!=nil&&(len(data)==0||len(data)>t.limit){return fmt.Errorf("invalid overlay size: %s",key)}
 if len(p.changes)>=1060{return errors.New("overlay limit exceeded")}
 total:=len(data)
 for _,c:=range p.changes{total+=len(c.data);old,_:=overlayByKey(c.key);if old.dst==t.dst{return fmt.Errorf("duplicate overlay target: %s",t.dst)}}
 if total>32*1024*1024{return errors.New("overlay data exceeds 32 MiB")}
 p.changes=append(p.changes,overlayChange{key,data});return nil
}
// Backend is injectable: host tests exercise the real journal and staging
// without privileged mounts. Real paths remain fixed in the production backend.
type overlayOps interface {
 owned(src,dst string)(bool,error)
 check(dst string)error
 read(dst string,limit int)([]byte,error)
 mount(src,dst string)error
 unmount(dst string)error
}
type linuxOverlay struct{}
func(linuxOverlay) owned(src,dst string)(bool,error){
 b,e:=os.ReadFile("/proc/self/mountinfo");if e!=nil{return false,e}
 count:=0
 for _,l:=range strings.Split(string(b),"\n"){f:=strings.Fields(l);if len(f)>5&&f[4]==dst{count++}}
 if count==0{return false,nil}
 if count!=1{return false,fmt.Errorf("stacked or foreign mount: %s",dst)}
 a,e:=os.Lstat(src);if e!=nil||!a.Mode().IsRegular(){return false,fmt.Errorf("foreign mount: %s",dst)}
 z,e:=os.Lstat(dst);if e!=nil||!z.Mode().IsRegular()||!os.SameFile(a,z){return false,fmt.Errorf("foreign mount: %s",dst)}
 return true,nil
}
func(linuxOverlay) check(dst string)error{
 // Refuse symlink components, including the destination's parent directories.
 for p:=dst;p!="/"&&p!=".";p=filepath.Dir(p){
  st,e:=os.Lstat(p);if e!=nil{return e}
  if p==dst{if !st.Mode().IsRegular(){return fmt.Errorf("not a regular target: %s",dst)}}else if !st.IsDir(){return fmt.Errorf("unsafe target parent: %s",p)}
 }
 return nil
}
func(linuxOverlay) read(dst string,limit int)([]byte,error){return customRead(dst,limit)}
func(linuxOverlay) mount(src,dst string)error{return syscall.Mount(src,dst,"",syscall.MS_BIND,"")}
func(linuxOverlay) unmount(dst string)error{return syscall.Unmount(dst,0)}

func buildOverlayPlan(root,tmp string,ops overlayOps)(overlayPlan,error){
 p:=overlayPlan{desired:map[customKind]string{}}
 for _,k:=range []customKind{customFont,customBG,customCover,customDots}{
  n,e:=selected(root,k);if e!=nil{return p,e};p.desired[k]=n
 }
 var font,bg,face []byte
 scale,e:=selectedFontScale(root);if e!=nil{return p,e};p.desired[fontSizeKey]=scale
 themeFonts,e:=themeFontsSetting(root);if e!=nil{return p,e};p.desired[themeFontsKey]=themeFonts
 if n:=p.desired[customFont];n!=""{
  b,e:=readCustomAsset(root,customFont,n);if e!=nil{return p,e}
  // Before b is sized in place. A font that can't stand in leaves the theme faces stock.
  if themeFonts!="off"{if f,e:=themeFace(b);e==nil{face=f}}
  font,e=systemFontBytes(root,b);if e!=nil{return p,e}
  // A custom overlay may not supply a trustworthy stock baseline. A later stock-size change needs Stock/Default first.
  on,e:=ops.owned(filepath.Join(tmp,"font.ttf"),fontTarget);if e!=nil{return p,e};if !on{if e=ops.check(fontTarget);e!=nil{return p,e};orig,e:=ops.read(fontTarget,fontAssetLimit);if e==nil&&fontData(orig)==nil{if e=saveFontBaseline(root,tmp,orig);e!=nil{return p,e}}}
 }else if scale!=""{
  on,e:=ops.owned(filepath.Join(tmp,"font.ttf"),fontTarget);if e!=nil{return p,e}
  var b []byte
  if on{
   baseline:=fontBaseline(root,tmp)
   if baseline==""{return p,errors.New("Select Stock and Default, apply, then choose a font size")}
   b,e=customRead(baseline,fontAssetLimit)
  }else{
   if e=ops.check(fontTarget);e!=nil{return p,e}
   b,e=ops.read(fontTarget,fontAssetLimit)
   if e==nil{if e=fontData(b);e==nil{e=saveFontBaseline(root,tmp,b)}}
  }
  if e!=nil{return p,e}
  font,e=stockFontBytes(b,scale);if e!=nil{return p,e}
 }
 if n:=p.desired[customBG];n!=""{
  b,e:=readCustomAsset(root,customBG,n);if e!=nil{return p,e};im,e:=backgroundImage(b);if e!=nil{return p,e}
  var out bytes.Buffer;if e=png.Encode(&out,backgroundScale(im,375,288));e!=nil{return p,e};bg=out.Bytes()
 }
 for _,c:=range []overlayChange{{"font.ttf",font},{"np.png",bg}}{if e:=p.add(c.key,c.data);e!=nil{return p,e}}
 if e=addThemeFontOverlays(&p,tmp,ops,face,scale);e!=nil{return p,e}
 dots,e:=selectedDots(root,p.desired[customDots],p.desired[customIcons]);if e!=nil{return p,e}
 if e=addPageOverlays(&p,tmp,ops,bg!=nil,dots);e!=nil{return p,e}
 // Retired packs are never activated again; detach only owned legacy mounts.
 if e=stalePackOverlays(tmp,&p);e!=nil{return p,e}
 var covers [][]byte
 if n:=p.desired[customCover];n!=""{b,e:=readCustomAsset(root,customCover,n);if e!=nil{return p,e};im,e:=backgroundImage(b);if e!=nil{return p,e};covers,e=coverImages(im);if e!=nil{return p,e}}
 for i,c:=range coverSizes{var data []byte;if covers!=nil{data=covers[i]};if e:=p.add("cover-"+c.name+".png",data);e!=nil{return p,e}}
 return p,nil
}

// Dedicated asset destinations take priority over general icon packs.
func addPackOverlays(p *overlayPlan,icons,charging []packAsset)error{
 for _,a:=range icons{if reservedImage(a.name){continue};if e:=p.add("pack-"+a.name,a.data);e!=nil{return e}}
 for _,a:=range charging{if e:=p.add("charge-"+a.name,a.data);e!=nil{return e}}
 return nil
}

type overlayJournalEntry struct{ Key string; WasMounted, WantMounted bool; OldHash, NewHash string }
type overlayJournal struct { Version int; Entries []overlayJournalEntry }
func digestBytes(b []byte)string{return fmt.Sprintf("%x",sha256.Sum256(b))}
func journalDir(tmp string)string{return filepath.Join(tmp,"transaction")}
func readJournal(tmp string)(overlayJournal,error){
 var j overlayJournal
 b,e:=customRead(filepath.Join(journalDir(tmp),"plan.json"),512*1024);if e!=nil{return j,e}
 if e=json.Unmarshal(b,&j);e!=nil{return j,e};if j.Version!=1||len(j.Entries)>1060{return j,errors.New("invalid overlay journal")}
 seen:=map[string]bool{}
 for _,v:=range j.Entries{
  t,ok:=overlayByKey(v.Key);if !ok||seen[t.dst]||(!v.WasMounted&&!v.WantMounted)||v.WasMounted!=digestRE.MatchString(v.OldHash)||v.WantMounted!=digestRE.MatchString(v.NewHash){return j,errors.New("invalid journal entry")}
  seen[t.dst]=true
 }
 return j,nil
}
// The transaction directory is RAM-only. An interrupted process leaves its
// journal and previous bytes available for the next takeover invocation.
func recoverOverlay(tmp string,ops overlayOps)error{
 dir:=journalDir(tmp)
 st,e:=os.Lstat(dir);if os.IsNotExist(e){return nil};if e!=nil{return e};if !st.IsDir(){return errors.New("unsafe transaction directory")}
 j,e:=readJournal(tmp)
 if os.IsNotExist(e){return os.RemoveAll(dir)} // no mutation before journal publication
 if e!=nil{return e}
 // Check every target and backup before doing any rollback writes.
 for _,v:=range j.Entries{
  t,_:=overlayByKey(v.Key);src:=filepath.Join(tmp,v.Key)
  if _,e=ops.owned(src,t.dst);e!=nil{return e}
  if e=ops.check(t.dst);e!=nil{return e}
  if v.WasMounted{b,e:=customRead(filepath.Join(dir,"old-"+v.Key),t.limit);if e!=nil||digestBytes(b)!=v.OldHash{return fmt.Errorf("invalid rollback backup: %s",v.Key)}}
 }
 var failures []error
 for i:=len(j.Entries)-1;i>=0;i--{
  v:=j.Entries[i];t,_:=overlayByKey(v.Key);src:=filepath.Join(tmp,v.Key)
  mounted,e:=ops.owned(src,t.dst)
  if e==nil&&mounted{e=ops.unmount(t.dst)}
  if e==nil&&v.WasMounted{
   b,err:=customRead(filepath.Join(dir,"old-"+v.Key),t.limit);e=err
   if e==nil{e=atomicFile(src,b)};if e==nil{e=ops.mount(src,t.dst)}
  }
  if e!=nil{failures=append(failures,fmt.Errorf("restore %s: %w",v.Key,e))}
 }
 if e=errors.Join(failures...);e!=nil{return e}
 return finishJournal(dir)
}
func finishJournal(dir string)error{
 // Removing the journal is the commit point. A later process can discard
 // remaining staged files, but must not roll back a completed transaction.
 if e:=os.Remove(filepath.Join(dir,"plan.json"));e!=nil{return e}
 return os.RemoveAll(dir)
}
func executeOverlay(tmp string,p overlayPlan,ops overlayOps)error{
 if e:=recoverOverlay(tmp,ops);e!=nil{return fmt.Errorf("recover overlay: %w",e)}
 dir:=journalDir(tmp);if e:=os.Mkdir(dir,0700);e!=nil{return e}
 published:=false
 defer func(){if !published{_ = os.RemoveAll(dir)}}()
 j:=overlayJournal{Version:1}
 seen:=map[string]bool{}
 total:=0
 for _,c:=range p.changes{
  total+=len(c.data);if total>32*1024*1024{return errors.New("overlay data exceeds 32 MiB")}
  t,ok:=overlayByKey(c.key);if !ok||seen[t.dst]||len(p.changes)>1060||len(c.data)>t.limit||(c.data!=nil&&len(c.data)==0){return errors.New("invalid overlay plan")}
  seen[t.dst]=true
  src:=filepath.Join(tmp,c.key)
  on,e:=ops.owned(src,t.dst);if e!=nil{return e}
  if !on&&c.data==nil{continue}
  if e=ops.check(t.dst);e!=nil{return e}
  v:=overlayJournalEntry{Key:c.key,WasMounted:on,WantMounted:c.data!=nil}
  if on{b,e:=customRead(src,t.limit);if e!=nil{return e};v.OldHash=digestBytes(b);if e=atomicFile(filepath.Join(dir,"old-"+c.key),b);e!=nil{return e}}
  if c.data!=nil{v.NewHash=digestBytes(c.data);if e=atomicFile(filepath.Join(dir,"new-"+c.key),c.data);e!=nil{return e}}
  j.Entries=append(j.Entries,v)
 }
 if len(j.Entries)==0{return nil}
 // Validate staged contents and ownership again before the first mutation.
 for _,v:=range j.Entries{
  t,_:=overlayByKey(v.Key);src:=filepath.Join(tmp,v.Key);on,e:=ops.owned(src,t.dst);if e!=nil{return e};if on!=v.WasMounted{return errors.New("mount changed during staging")}
  if e=ops.check(t.dst);e!=nil{return e}
  if v.WasMounted{b,e:=customRead(src,t.limit);if e!=nil||digestBytes(b)!=v.OldHash{return errors.New("previous overlay changed during staging")}}
  if v.WantMounted{b,e:=customRead(filepath.Join(dir,"new-"+v.Key),t.limit);if e!=nil||digestBytes(b)!=v.NewHash{return errors.New("staged asset changed")}}
 }
 data,e:=json.Marshal(j);if e!=nil{return e};if e=atomicFile(filepath.Join(dir,"plan.json"),data);e!=nil{return e};published=true
 fail:=func(err error)error{return errors.Join(err,recoverOverlay(tmp,ops))}
 for _,v:=range j.Entries{
  t,_:=overlayByKey(v.Key);src:=filepath.Join(tmp,v.Key)
  on,e:=ops.owned(src,t.dst);if e!=nil{return fail(e)};if on!=v.WasMounted{return fail(errors.New("mount changed during apply"))}
  if on{if e=ops.unmount(t.dst);e!=nil{return fail(e)}}
  if v.WantMounted{
   // A rename never modifies the inode of a currently mounted asset.
   if e=os.Rename(filepath.Join(dir,"new-"+v.Key),src);e!=nil{return fail(e)}
   if e=ops.mount(src,t.dst);e!=nil{return fail(fmt.Errorf("apply %s: %w",v.Key,e))}
  }
 }
 if e:=finishJournal(dir);e!=nil{return e}
 // Detached sources no longer have rollback value. Clean them only after
 // the journal commit, and only for explicitly planned stock restores.
 for _,v:=range j.Entries{if !v.WantMounted{_ = os.Remove(filepath.Join(tmp,v.Key))}}
 for _,c:=range p.changes{if c.data==nil{t,_:=overlayByKey(c.key);if on,e:=ops.owned(filepath.Join(tmp,c.key),t.dst);e==nil&&!on{_ = os.Remove(filepath.Join(tmp,c.key))}}}
 return nil
}

// Discover old registered pack sources for a future pack replacement or reset.
// Return only valid names; ownership is checked by the transaction backend.
func stalePackOverlays(tmp string,p *overlayPlan)error{
 entries,e:=os.ReadDir(tmp);if e!=nil{return e}
 present:=map[string]bool{};for _,c:=range p.changes{present[c.key]=true}
 var names []string
 for _,v:=range entries{n:=v.Name();if present[n]||(!strings.HasPrefix(n,"pack-")&&!strings.HasPrefix(n,"charge-"))||!v.Type().IsRegular(){continue};if _,ok:=overlayByKey(n);ok{names=append(names,n)}}
 sort.Strings(names);for _,n:=range names{if e=p.add(n,nil);e!=nil{return e}};return nil
}

// Known firmware geometry sets use these alternate files, not arbitrary paths.
func extraPageTargets()[]overlayTarget{
 var out []overlayTarget
 for _,n:=range []string{"playing_page_stock.bin","classic-light_playing_page.bin","classic-light-text_playing_page.bin","compact_playing_page.bin"}{out=append(out,overlayTarget{n,filepath.Join(filepath.Dir(pageTarget),n),262144})}
 return out
}
func addPageOverlays(p *overlayPlan,tmp string,ops overlayOps,background bool,dots *dotPair)error{
 targets:=append([]overlayTarget{{"playing_page.bin",pageTarget,262144}},extraPageTargets()...)
 for i,t:=range targets{
  // Legacy background support uses iPod layouts; centred receives dots only.
  bg:=background&&t.key!="playing_page_stock.bin"
  on,e:=ops.owned(filepath.Join(tmp,t.key),t.dst);if e!=nil{return e}
  if !bg&&dots==nil{if e=p.add(t.key,nil);e!=nil{return e};continue}
  if e=ops.check(t.dst);e!=nil{
   if i!=0&&!on&&os.IsNotExist(e){continue};return e
  }
  baseline:=filepath.Join(tmp,"original-"+t.key)
  var raw []byte
  if on{
   raw,e=customRead(baseline,t.limit)
   if os.IsNotExist(e){
    if dots!=nil{return errors.New("Restore old Now Playing background to Stock and apply before changing page colors")}
    // A pre-M5 background mount may be reused unchanged in background-only mode.
    raw,e=ops.read(t.dst,t.limit)
   }
  }else{
   raw,e=ops.read(t.dst,t.limit)
   if e==nil{e=atomicFile(baseline,raw)}
  }
  if e!=nil{return e}
  if dots!=nil{raw,e=patchPageDots(raw,*dots);if e!=nil{return fmt.Errorf("%s: %w",t.key,e)}}
  if bg{raw,e=patchPlayingPage(raw);if e!=nil{return e}}
  if e=p.add(t.key,raw);e!=nil{return e}
 }
 return nil
}

// Customizer (q2-customizer) bind-mounts its own /tmp copies over the same
// targets. Toolbox refuses foreign mounts, so these, and only these (same
// inode as Customizer's own source), are detached before an apply.
var customizerMounts=[][2]string{{"/tmp/q2-custom-font.ttf",fontTarget},{"/tmp/q2-custom-playing_page.bin",pageTarget},{"/tmp/q2-custom-np_bg.png",bgTarget}}
func detachCustomizer(ops overlayOps)error{
 var failures []error
 for _,m:=range customizerMounts{
  if on,e:=ops.owned(m[0],m[1]);e==nil&&on{if e=ops.unmount(m[1]);e!=nil{failures=append(failures,fmt.Errorf("detach Customizer %s: %w",filepath.Base(m[1]),e))}}
 }
 return errors.Join(failures...)
}
