package api

import (
 "encoding/json"
 "os"
 "path/filepath"
 "testing"
 "time"
)

func withAuditTestDirectory(t *testing.T) {
 t.Helper()
 dir:=t.TempDir()
 previous,err:=os.Getwd();if err!=nil{t.Fatal(err)}
 if err:=os.Chdir(dir);err!=nil{t.Fatal(err)}
 t.Cleanup(func(){_ = os.Chdir(previous)})
}

func TestConfigurationAuditHashChain(t *testing.T) {
 withAuditTestDirectory(t)
 event:=configActivationAuditEvent{RevisionID:"rev-one",Action:"gateway_config_replace",Actor:"management-api",Status:"pending",OccurredAt:time.Date(2026,12,5,1,0,0,0,time.UTC)}
 if err:=appendConfigActivationAudit(event);err!=nil{t.Fatal(err)}
 event.Status="active";event.OccurredAt=event.OccurredAt.Add(time.Second)
 if err:=appendConfigActivationAudit(event);err!=nil{t.Fatal(err)}
 result,err:=verifyConfigurationAuditChain();if err!=nil{t.Fatal(err)}
 if result["valid"]!=true||result["checked_events"]!=2{t.Fatalf("unexpected verification result: %#v",result)}
}

func TestConfigurationAuditDetectsTampering(t *testing.T) {
 withAuditTestDirectory(t)
 event:=configActivationAuditEvent{RevisionID:"rev-one",Action:"gateway_config_replace",Actor:"operator",Status:"pending",OccurredAt:time.Now().UTC()}
 if err:=appendConfigActivationAudit(event);err!=nil{t.Fatal(err)}
 events,err:=readConfigActivationAuditRaw();if err!=nil{t.Fatal(err)}
 events[0].Actor="attacker"
 payload,err:=json.Marshal(events[0]);if err!=nil{t.Fatal(err)}
 path:=configActivationAuditPath()
 if err:=os.WriteFile(path,append(payload,'\n'),0600);err!=nil{t.Fatal(err)}
 result,err:=verifyConfigurationAuditChain();if err!=nil{t.Fatal(err)}
 if result["valid"]!=false||result["invalid_event"]!=1||result["reason"]!="event_hash_mismatch"{t.Fatalf("expected tampering to be detected: %#v",result)}
}

func TestConfigurationAuditAcceptsLegacyRecordsAsUnverifiedAnchors(t *testing.T) {
 withAuditTestDirectory(t)
 dir:=filepath.Dir(configActivationAuditPath());if err:=os.MkdirAll(dir,0700);err!=nil{t.Fatal(err)}
 legacy:=configActivationAuditEvent{RevisionID:"rev-legacy",Action:"gateway_config_replace",Actor:"management-api",Status:"active",OccurredAt:time.Now().UTC()}
 payload,err:=json.Marshal(legacy);if err!=nil{t.Fatal(err)}
 if err:=os.WriteFile(configActivationAuditPath(),append(payload,'\n'),0600);err!=nil{t.Fatal(err)}
 result,err:=verifyConfigurationAuditChain();if err!=nil{t.Fatal(err)}
 if result["valid"]!=true||result["legacy_events"]!=1{t.Fatalf("expected legacy event to be reported: %#v",result)}
 if err:=appendConfigActivationAudit(configActivationAuditEvent{RevisionID:"rev-new",Action:"gateway_config_replace",Status:"pending"});err!=nil{t.Fatal(err)}
 result,err=verifyConfigurationAuditChain();if err!=nil{t.Fatal(err)}
 if result["valid"]!=true||result["checked_events"]!=2{t.Fatalf("expected chained event after legacy anchor: %#v",result)}
}
