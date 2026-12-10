package main

import (
    "bytes"
    "image"
    "image/color"
    "image/gif"
    "net/http"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func sampleBootGIF(t *testing.T) []byte {
    var buf bytes.Buffer
    frame:=image.NewPaletted(image.Rect(0,0,375,320), color.Palette{color.Black,color.White})
    second:=image.NewPaletted(frame.Rect,frame.Palette)
    second.Pix[0]=1
    if err:=gif.EncodeAll(&buf,&gif.GIF{Image:[]*image.Paletted{frame,second},Delay:[]int{10,10}});err!=nil{t.Fatal(err)}
    return buf.Bytes()
}

func TestSavedBootPreview(t *testing.T) {
    root:=t.TempDir()
    d:=filepath.Join(root,"bootanimations")
    if err:=os.Mkdir(d,0755);err!=nil{t.Fatal(err)}
    if err:=os.WriteFile(filepath.Join(d,"Saved file.GIF"),sampleBootGIF(t),0644);err!=nil{t.Fatal(err)}
    s:=store{root:root,tab:3}
    s.refreshBoot()
    if len(s.bootEntries)!=1 {t.Fatal(s.bootEntries)}
    s.c=&http.Client{}
    s.results=make(chan result,1)
    for _,e:=range []event{{kind:'k',act:'u',code:keyCentre},{kind:'t',act:'u',y:rowsTop()+5}}{
        s.handleBoot(e,&wheelMotion{})
        if s.busy!="BOOTGET"{t.Fatal(s.busy)}
        r:=<-s.results
        s.cancel();s.busy=""
        if r.err!=nil||r.animation==nil||s.applyRequested{t.Fatal(r.err)}
        s.beginBootPreview(r.animation)
        s.handleBoot(event{kind:'k',act:'u',code:keyReturn},&wheelMotion{})
        if s.bootAnimation!=nil||s.applyRequested{t.Fatal("Back applied a GIF")}
    }
}

func TestHiddenHelper(t *testing.T){
    b,err:=os.ReadFile("card/apply-q2app")
    if err!=nil||!strings.Contains(string(b),"hidden=1\n")||strings.Contains(string(b),"row=")||!strings.Contains(string(b),"takeover=1\n"){t.Fatal(string(b),err)}
}

func TestBootSlot(t *testing.T){
    if _,err:=os.Stat("/usr/bin/ffmpeg");err!=nil{t.Skip("ffmpeg unavailable")}
    d:=t.TempDir()
    marker:=filepath.Join(d,"boot-gif")
    if err:=os.WriteFile(marker,[]byte("a\nold.gif"),0644);err!=nil{t.Fatal(err)}
    if err:=installStartup(d,"bad.gif",[]byte("bad"));err==nil{t.Fatal("bad GIF accepted")}
    if b,_:=os.ReadFile(marker);string(b)!="a\nold.gif"{t.Fatal("lost prior choice")}
    if err:=installStartup(d,"wave.gif",sampleBootGIF(t));err!=nil{t.Fatal(err)}
    if b,_:=os.ReadFile(marker);string(b)!="b\nwave.gif"{t.Fatal(string(b))}
}
