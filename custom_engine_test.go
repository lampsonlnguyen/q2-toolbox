package main

import (
 "errors"
 "fmt"
 "os"
 "path/filepath"
 "testing"
)
type mockOverlay struct {
 mounted map[string]string
 foreign map[string]bool
 stock map[string][]byte
 failMount string
 failOnce bool
 mutations int
}
func(m *mockOverlay)owned(src,dst string)(bool,error){
 if m.foreign[dst]{return false,errors.New("foreign")}
 if p:=m.mounted[dst];p!=""{if p!=src{return false,errors.New("wrong source")};return true,nil};return false,nil
}
func(m *mockOverlay)check(dst string)error{if _,ok:=m.stock[dst];!ok{return os.ErrNotExist};return nil}
func(m *mockOverlay)read(dst string,limit int)([]byte,error){if p:=m.mounted[dst];p!=""{return customRead(p,limit)};return m.stock[dst],nil}
func(m *mockOverlay)mount(src,dst string)error{
 m.mutations++
 if dst==m.failMount&&m.failOnce{m.failOnce=false;return errors.New("injected mount failure")}
 m.mounted[dst]=src;return nil
}
func(m *mockOverlay)unmount(dst string)error{m.mutations++;delete(m.mounted,dst);return nil}
func overlayFixture(t *testing.T)(string,*mockOverlay){
 t.Helper();tmp:=t.TempDir();m:=&mockOverlay{mounted:map[string]string{},foreign:map[string]bool{},stock:map[string][]byte{}}
 for _,v:=range overlayTargets(){m.stock[v.dst]=[]byte("stock")}
 return tmp,m
}
func TestOverlayRollbackAndRestore(t *testing.T){
 tmp,m:=overlayFixture(t)
 old:=filepath.Join(tmp,"font.ttf");if e:=os.WriteFile(old,[]byte("old"),0600);e!=nil{t.Fatal(e)};m.mounted[fontTarget]=old
 p:=overlayPlan{};if e:=p.add("font.ttf",[]byte("new"));e!=nil{t.Fatal(e)};if e:=p.add("np.png",[]byte("new bg"));e!=nil{t.Fatal(e)}
 m.failMount=bgTarget;m.failOnce=true
 if e:=executeOverlay(tmp,p,m);e==nil{t.Fatal("expected failure")}
 b,e:=os.ReadFile(old);if e!=nil||string(b)!="old"||m.mounted[fontTarget]!=old||m.mounted[bgTarget]!=""{t.Fatal("rollback",string(b),e,m.mounted)}
 if _,e=os.Stat(journalDir(tmp));!os.IsNotExist(e){t.Fatal("journal not cleared",e)}
 if e=executeOverlay(tmp,p,m);e!=nil{t.Fatal(e)}
 reset:=overlayPlan{};_ = reset.add("font.ttf",nil);_ = reset.add("np.png",nil)
 if e=executeOverlay(tmp,reset,m);e!=nil||len(m.mounted)!=0{t.Fatal("restore",e,m.mounted)}
}
func TestOverlayPreflightDoesNotMutate(t *testing.T){
 tmp,m:=overlayFixture(t)
 p:=overlayPlan{};_ = p.add("font.ttf",[]byte("font"));_ = p.add("np.png",[]byte("bg"))
 m.foreign[bgTarget]=true
 if e:=executeOverlay(tmp,p,m);e==nil||m.mutations!=0{t.Fatal("foreign mount preflight",e,m.mutations)}
 delete(m.foreign,bgTarget);delete(m.stock,bgTarget)
 if e:=executeOverlay(tmp,p,m);e==nil||m.mutations!=0{t.Fatal("missing target preflight",e,m.mutations)}
}
func TestOverlayInterruptedRecovery(t *testing.T){
 tmp,m:=overlayFixture(t);dir:=journalDir(tmp);if e:=os.Mkdir(dir,0700);e!=nil{t.Fatal(e)}
 old:=[]byte("old");next:=[]byte("new")
 if e:=os.WriteFile(filepath.Join(dir,"old-font.ttf"),old,0600);e!=nil{t.Fatal(e)}
 src:=filepath.Join(tmp,"font.ttf");if e:=os.WriteFile(src,next,0600);e!=nil{t.Fatal(e)};m.mounted[fontTarget]=src
 data:=fmt.Sprintf("{\"Version\":1,\"Entries\":[{\"Key\":\"font.ttf\",\"WasMounted\":true,\"WantMounted\":true,\"OldHash\":\"%s\",\"NewHash\":\"%s\"}]}",digestBytes(old),digestBytes(next))
 if e:=os.WriteFile(filepath.Join(dir,"plan.json"),[]byte(data),0600);e!=nil{t.Fatal(e)}
 if e:=recoverOverlay(tmp,m);e!=nil{t.Fatal(e)}
 b,e:=os.ReadFile(src);if e!=nil||string(b)!="old"||m.mounted[fontTarget]!=src{t.Fatal("recovery",string(b),e)}
}
func TestPackOverlayPriority(t *testing.T){
 p:=overlayPlan{};_ = p.add("np.png",[]byte("dedicated"))
 icons:=[]packAsset{{filepath.Base(bgTarget),[]byte("icon")},{"big_charge1.png",[]byte("icon")},{"bar.png",[]byte("bar")}}
 charging:=[]packAsset{{"big_charge1.png",[]byte("charge")}}
 if e:=addPackOverlays(&p,icons,charging);e!=nil{t.Fatal(e)}
 if len(p.changes)!=3||p.changes[1].key!="pack-bar.png"||p.changes[2].key!="charge-big_charge1.png"{t.Fatal(p.changes)}
 if e:=p.add("pack-../evil.png",[]byte("bad"));e==nil{t.Fatal("traversal")}
 if e:=p.add("pack-bar.png",[]byte("duplicate"));e==nil{t.Fatal("duplicate")}
}
func TestPersistentOriginalAndAbsent(t *testing.T){
 dir:=t.TempDir();name:="boot-logo.jpg";path:=filepath.Join(dir,name)
 if e:=os.WriteFile(path,[]byte("original"),0600);e!=nil{t.Fatal(e)}
 for _,v:=range []string{"one","two"}{if e:=changePersistent(dir,name,[]byte(v));e!=nil{t.Fatal(e)}}
 if e:=changePersistent(dir,name,nil);e!=nil{t.Fatal(e)}
 b,e:=os.ReadFile(path);st,se:=os.Stat(path);if e!=nil||se!=nil||string(b)!="original"||st.Mode().Perm()!=0600{t.Fatal("original restore",e,se)}
 name="q2-cjk.ttf";path=filepath.Join(dir,name)
 if e:=changePersistent(dir,name,[]byte("new"));e!=nil{t.Fatal(e)}
 if e:=changePersistent(dir,name,nil);e!=nil{t.Fatal(e)}
 if _,e:=os.Stat(path);!os.IsNotExist(e){t.Fatal("prior absence",e)}
}
func TestPersistentExternalConflict(t *testing.T){
 dir:=t.TempDir();name:="boot-logo.jpg";path:=filepath.Join(dir,name)
 if e:=changePersistent(dir,name,[]byte("ours"));e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(path,[]byte("external"),0644);e!=nil{t.Fatal(e)}
 if e:=changePersistent(dir,name,nil);e==nil{t.Fatal("external override accepted")}
 b,e:=os.ReadFile(path);if e!=nil||string(b)!="external"{t.Fatal("external changed",e)}
 if e:=changePersistent(dir,"../bad",[]byte("x"));e==nil{t.Fatal("traversal accepted")}
}
func TestPersistentInterruptedReceipt(t *testing.T){
 dir:=t.TempDir();name:="boot-logo.jpg"
 if e:=changePersistent(dir,name,[]byte("one"));e!=nil{t.Fatal(e)}
 target,receipt,limit,e:=persistentPaths(dir,name);if e!=nil{t.Fatal(e)}
 r,e:=loadReceipt(receipt,limit);if e!=nil{t.Fatal(e)}
 v:=versionFor([]byte("two"),0644);r.Pending=&v
 if e=writeReceipt(receipt,r);e!=nil{t.Fatal(e)}
 if e=durableFile(target,[]byte("two"),0644);e!=nil{t.Fatal(e)}
 if e=changePersistent(dir,name,nil);e!=nil{t.Fatal(e)}
 if _,e=os.Stat(target);!os.IsNotExist(e){t.Fatal("restore interrupted transaction",e)}
}

func TestEngineLockAndLargePackPlan(t *testing.T){
 dir:=t.TempDir();f,e:=lockCustomEngine(dir);if e!=nil{t.Fatal(e)}
 if other,e:=lockCustomEngine(dir);e==nil{other.Close();t.Fatal("concurrent transaction accepted")}
 f.Close();f,e=lockCustomEngine(dir);if e!=nil{t.Fatal(e)};f.Close()
 p:=overlayPlan{}
 for _,v:=range overlayTargets(){if e:=p.add(v.key,nil);e!=nil{t.Fatal(e)}}
 icons:=make([]packAsset,512);for i:=range icons{icons[i]=packAsset{fmt.Sprintf("icon_%d.png",i),[]byte("test")}}
 charge:=make([]packAsset,12);for i:=range charge{charge[i]=packAsset{fmt.Sprintf("big_charge%d.png",i+1),[]byte("test")}}
 if e:=addPackOverlays(&p,icons,charge);e!=nil||len(p.changes)!=536{t.Fatal("512-asset pack plus dedicated targets",len(p.changes),e)}
}
func TestCustomizerMountsDetachedOnly(t *testing.T){
 _,m:=overlayFixture(t)
 m.mounted[fontTarget]="/tmp/q2-custom-font.ttf";m.mounted[bgTarget]="/elsewhere/np.png"
 if e:=detachCustomizer(m);e!=nil{t.Fatal(e)}
 if m.mounted[fontTarget]!=""||m.mounted[bgTarget]!="/elsewhere/np.png"{t.Fatal("wrong detach",m.mounted)}
}
