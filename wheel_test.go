package main
import("os";"path/filepath";"testing";"time")
func TestWheelSensitivityMatchesQ2(t *testing.T){
 for _,tc:=range []struct{pct,raw int}{{10,140},{20,70},{50,28},{100,14},{200,7}}{
  p:=filepath.Join(t.TempDir(),"config.ini");if err:=os.WriteFile(p,[]byte("[Q2POD]\nWHEELSENSITIVITY="+itoaWheel(tc.pct)+"\n"),0600);err!=nil{t.Fatal(err)}
  w:=wheelMotion{units:wheelUnits(p)};now:=time.Unix(1,0)
  if n:=w.steps(-tc.raw,now);n!=1{t.Fatalf("%d%%: %d",tc.pct,n)}
 }
}
func itoaWheel(n int)string{switch n{case 10:return "10";case 20:return "20";case 50:return "50";case 100:return "100";case 200:return "200"};return ""}
func TestWheelCarryAndReversal(t *testing.T){
 w:=wheelMotion{units:wheelDefault};now:=time.Unix(1,0)
 if w.steps(-14,now)!=0||w.steps(-14,now.Add(100*time.Millisecond))!=1{t.Fatal("continuous travel")}
 w.reset();w.steps(-20,now);if w.steps(-10,now.Add(150*time.Millisecond))!=0{t.Fatal("stale carry")}
 w.reset();w.steps(-20,now);if w.steps(28,now.Add(20*time.Millisecond))!=-1{t.Fatal("reversal")}
 w.reset();w.steps(-20,now);w.reset();if w.steps(-10,now.Add(20*time.Millisecond))!=0{t.Fatal("reset")}
 if w.steps(-100000,now.Add(time.Second))!=7{t.Fatal("bounded travel")}
}
func TestWheelUsesArrivalTime(t *testing.T){
 w:=wheelMotion{units:wheelDefault};now:=time.Unix(1,0)
 if w.eventSteps(event{kind:'w',code:-14,at:now})!=0||w.eventSteps(event{kind:'w',code:-14,at:now.Add(20*time.Millisecond)})!=1{t.Fatal("arrival time")}
}
