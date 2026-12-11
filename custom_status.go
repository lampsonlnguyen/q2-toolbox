package main

import (
 "encoding/json"
 "errors"
 "path/filepath"
 "time"
)

type customizationStatus struct {
 Version int
 Phase string
 Desired map[customKind]string
 LastApplied map[customKind]string
 Error string
 Updated string
}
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
 ops:=linuxOverlay{}
 if e:=recoverOverlay(customTmp,ops);e!=nil{return fail(e)}
 for _,k:=range allCustomKinds{n,e:=selected(root,k);if e!=nil{return fail(e)};s.Desired[k]=n}
 p,e:=buildOverlayPlan(root,customTmp,ops);if e!=nil{return fail(e)}
 s.Phase="prepared";s.Error=""
 if e=writeCustomStatus(root,s);e!=nil{return fail(e)}
 if e=executeOverlay(customTmp,p,ops);e!=nil{return fail(e)}
 s.Phase="applied";s.LastApplied=p.desired
 if e=writeCustomStatus(root,s);e!=nil{return fail(e)};return nil
}
