package auditarchive

import (
 "context"
 "testing"
 "time"
)
func TestBuildAndVerifySegment(t *testing.T){
 signer:=HMACSigner{Key:[]byte("0123456789abcdef0123456789abcdef")}
 events:=[]byte("{\"event_hash\":\"h1\",\"previous_event_hash\":\"\"}\n{\"event_hash\":\"h2\",\"previous_event_hash\":\"h1\"}\n")
 s,err:=Build(context.Background(),"segment-1",time.Now(),"",events,signer);if err!=nil{t.Fatal(err)}
 if err:=Verify(context.Background(),s,signer);err!=nil{t.Fatal(err)}
}
func TestVerifyRejectsTampering(t *testing.T){
 signer:=HMACSigner{Key:[]byte("0123456789abcdef0123456789abcdef")}
 events:=[]byte("{\"event_hash\":\"h1\",\"previous_event_hash\":\"\"}\n")
 s,err:=Build(context.Background(),"segment-1",time.Now(),"",events,signer);if err!=nil{t.Fatal(err)}
 s.Events[0]='[';if err:=Verify(context.Background(),s,signer);err==nil{t.Fatal("expected tamper rejection")}
}
func TestBuildRequiresCompleteChainedEvents(t *testing.T){
 signer:=HMACSigner{Key:[]byte("0123456789abcdef0123456789abcdef")}
 if _,err:=Build(context.Background(),"segment-1",time.Now(),"",[]byte("{\"event_hash\":\"h1\"}"),signer);err==nil{t.Fatal("expected missing newline rejection")}
 if _,err:=Build(context.Background(),"segment-1",time.Now(),"",[]byte("{\"event_hash\":\"\"}\n"),signer);err==nil{t.Fatal("expected missing hash rejection")}
}
