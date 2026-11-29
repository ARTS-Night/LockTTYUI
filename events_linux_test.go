//go:build linux

package main

import (
 "fmt"
 "strings"
 "testing"
 "time"
)

func TestEventStreamDedupAndWrap(t *testing.T){
 var events eventStream
 now:=time.Date(2026,1,1,12,34,56,0,time.UTC)
 events.add(now,"INFO","same")
 events.add(now.Add(time.Second),"INFO","same")
 if events.count!=1||events.items[0].at!=now{t.Fatal("consecutive duplicate was recorded")}
 events.add(now,"WARN","same")
 if events.count!=2{t.Fatal("different severity was suppressed")}
 for i:=0;i<7;i++{events.add(now,"INFO",fmt.Sprintf("event %d",i))}
 lines:=events.lines(3)
 if events.count!=6||len(lines)!=4{t.Fatal(events.count,lines)}
 for i,want:=range []string{"event 4","event 5","event 6"}{if !strings.Contains(lines[i+1],want){t.Fatal(lines)}}
 if !strings.Contains(lines[1],"12:34:56")||!strings.Contains(lines[1],"[INFO]"){t.Fatal(lines)}
 events.add(now,"INFO","same")
 if !strings.Contains(events.lines(1)[1],"same"){t.Fatal("non-consecutive event was suppressed")}
 if len(events.lines(0))!=0{t.Fatal("zero limit")}
}

func TestCompactDashboardEventsFit(t *testing.T){
 now:=time.Date(2026,1,1,12,34,56,0,time.UTC)
 var events eventStream
 for i:=0;i<4;i++{events.add(now,"WARN",fmt.Sprintf("event %d",i))}
 history:=make([]float64,60)
 for _,tc:=range []struct{height,want int}{{8,0},{10,1},{12,3}}{
  frame:=dashboard(now,39,tc.height,true,true,time.Second,history,history,history,history,history,nil,systemInfo{},now,[4]float64{},nil,hardwareInfo{events:&events},0,0,1024)
  if got:=strings.Count(frame,"[WARN]");got!=tc.want{t.Fatalf("height %d: got %d events, want %d",tc.height,got,tc.want)}
  if !strings.Contains(frame,"Ctrl+] LOGIN")||len(strings.Split(frame,"\r\n"))!=tc.height{t.Fatalf("height %d: footer or bounds: %q",tc.height,frame)}
  if got:=strings.Count(frame,"\x1b[31m[WARN]\x1b[0m");got!=tc.want{t.Fatalf("height %d: got %d red warnings, want %d",tc.height,got,tc.want)}
 }
}

func TestEventSeverityColors(t *testing.T){
 var events eventStream
 for _,level:=range []string{"INFO","OK","WARN","FAIL"}{events.add(time.Time{},level,"message")}
 lines:=events.lines(4)
 for i,want:=range []string{"\x1b[90m[INFO]\x1b[0m","\x1b[32m[OK  ]\x1b[0m","\x1b[31m[WARN]\x1b[0m","\x1b[31m[FAIL]\x1b[0m"}{
  if !strings.Contains(lines[i+1],want){t.Fatalf("line %d: got %q, want %q",i,lines[i+1],want)}
 }
}
