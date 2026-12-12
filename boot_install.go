package main

import (
    "errors"
    "bytes"
    "context"
    "crypto/sha256"
    "fmt"
    "image/jpeg"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "syscall"
    "time"
)

// Only the hidden takeover helper writes the firmware's internal slots.
// The request lives in RAM and is consumed once, never at cold boot.
const bootRequest = "/tmp/q2-toolbox-startup"

func bootName(name string) bool {
    return len(name)>4 && len(name)<96 && name[0]!='.' &&
        !strings.ContainsAny(name,"/\\\r\n\x00") && strings.EqualFold(filepath.Ext(name),".gif")
}

func queueStartup(root, name, digest string) error {
    if !directApplyAvailable(root) {
        if !canApplyAtBoot() { return fmt.Errorf("Use Appearance > Startup Screen") }
        // Root, no handover: install it now; Q2 Pod plays it at its next start.
        if !bootName(name) || !digestRE.MatchString(digest) { return fmt.Errorf("Invalid GIF") }
        data,err:=customRead(filepath.Join(root,"bootanimations",name),bootMax)
        if err!=nil || fmt.Sprintf("%x",sha256.Sum256(data))!=digest { return fmt.Errorf("startup GIF changed") }
        if err=bootValidate(data); err!=nil { return err }
        if err=installStartup("/mnt/data",name,data); err!=nil { return err }
        return errStartupInstalled
    }
    if !bootName(name) || !digestRE.MatchString(digest) { return fmt.Errorf("Invalid GIF") }
    return atomicFile(bootRequest, []byte(digest+"\n"+name))
}

// errStartupInstalled: set now, nothing left for an apply.
var errStartupInstalled = errors.New("Startup animation set for the next start.")

func applyStartup() error {
    if _,err:=os.Stat("/tmp/q2-bt"); err!=nil { return nil }
    request,err:=customRead(bootRequest,160)
    if os.IsNotExist(err) { return nil }
    if err!=nil { return err }
    if err=os.Remove(bootRequest); err!=nil { return err }
    digest,name,ok:=strings.Cut(string(request),"\n")
    if !ok || !bootName(name) { return fmt.Errorf("invalid startup request") }
    data,err:=customRead(filepath.Join("/mnt/mmc/bootanimations",name),bootMax)
    if err!=nil || fmt.Sprintf("%x",sha256.Sum256(data))!=digest { return fmt.Errorf("startup GIF changed") }
    if err=bootValidate(data); err!=nil { return err }
    return installStartup("/mnt/data",name,data)
}

// Match Q2 Pod startup_pick.c. Only publish the marker after checking
// all frames, so a failed conversion leaves the active animation intact.
func installStartup(dir,name string,data []byte) error {
    marker:=filepath.Join(dir,"boot-gif")
    old,err:=customRead(marker,97)
    if err!=nil && !os.IsNotExist(err) { return err }
    slot:="a"
    if bytes.HasPrefix(old,[]byte("a\n")) { slot="b" }
    var fs syscall.Statfs_t
    if err=syscall.Statfs(dir,&fs); err!=nil { return err }
    if uint64(fs.Bavail)*uint64(fs.Bsize)<5<<20 { return fmt.Errorf("not enough startup storage") }
    target:=marker+"-"+slot
    if err=safeDir(target);err!=nil { return err }
    clear:=func(){
        for i:=1;i<=46;i++ { os.Remove(filepath.Join(target,fmt.Sprintf("%03d.jpg",i))) }
    }
    clear()
    if files,e:=os.ReadDir(target); e!=nil || len(files)!=0 { return fmt.Errorf("unexpected startup files") }
    committed:=false
    defer func(){if !committed {clear()}}()
    ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
    defer cancel()
    cmd:=exec.CommandContext(ctx,"/usr/bin/ffmpeg","-nostdin","-v","error","-xerror","-f","gif","-i","pipe:0",
        "-vf","fps=15,scale=375:320,transpose=1","-frames:v","46","-pix_fmt","yuvj444p","-q:v","2","-f","image2","-n",filepath.Join(target,"%03d.jpg"))
    cmd.Stdin=bytes.NewReader(data)
    cmd.Stderr=os.Stderr
    if err=cmd.Run();err!=nil { return err }
    frames,err:=os.ReadDir(target)
    if err!=nil || len(frames)==0 || len(frames)>46 {return fmt.Errorf("invalid startup frame count")}
    total:=0
    for i,f:=range frames {
        if f.Name()!=fmt.Sprintf("%03d.jpg",i+1) {return fmt.Errorf("missing startup frame")}
        b,e:=customRead(filepath.Join(target,f.Name()),(3<<20)-total)
        if e!=nil {return e}
        total+=len(b)
        cfg,e:=jpeg.DecodeConfig(bytes.NewReader(b))
        if e!=nil || cfg.Width!=320 || cfg.Height!=375 || !bytes.HasSuffix(b,[]byte{255,217}) {return fmt.Errorf("invalid startup frame")}
    }
    syscall.Sync()
    if err=atomicFile(marker,[]byte(slot+"\n"+name));err!=nil {return err}
    committed=true
    syscall.Sync()
    return nil
}
