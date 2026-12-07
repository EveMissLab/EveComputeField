package main

import (
 "fmt"
 "os"
 "testing"
)

// A trusted-plan adapter, not an authentication or distributed transaction layer.
func boundPlan(js []Job, n, epoch int, execution string) bool {
 if n < 2 || n > maxN || epoch <= 0 || execution == "" || len(js) != shards { return false }
 for i, j := range js {
  if !valid(j) || j.Fail || j.N != n || j.Epoch != epoch || j.Exec != execution || j.Shard != i { return false }
 }
 return true
}
func guardedRecovery(js []Job, rs []Reply, old Reply, saved, ref []byte, epoch int, execution string) bool {
 if !boundPlan(js, len(ref), epoch, execution) { return false }
 _, err := recoverOutput(js, rs, old, saved, ref)
 return err == nil
}
func guardedAssemble(js []Job, rs []Reply, ref []byte, epoch int, execution string) bool {
 if !boundPlan(js, len(ref), epoch, execution) { return false }
 _, err := assemble(js, rs, ref)
 return err == nil
}
func assignedReceipt(j Job, r Reply, ref []byte, expectedPID int) bool {
 return expectedPID > 0 && r.PID == expectedPID && verify(j, r, ref)
}
func TestClosure(t *testing.T) {
 n := 128; ref := reference(n); oldJob := jobs(n,1,"old")[0]; old := Reply{oldJob,segment(oldJob),0,os.Getpid()}; next := jobs(n,2,"new"); rest := []Reply{}
 for _,j := range next[1:] {rest = append(rest, Reply{j,segment(j),0,os.Getpid()})}
 if !guardedRecovery(next,rest,old,old.Bitmap,ref,2,"new") {t.Fatal("valid recovery rejected")}
 cases := []struct{name string; mutate func(*Job)}{
  {"target-attempt",func(j *Job){j.Attempt="wrong"}},
  {"target-shard",func(j *Job){j.Shard=7}},
  {"target-exec-empty",func(j *Job){j.Exec=""}},
  {"target-fail-flag",func(j *Job){j.Fail=true}},
  {"target-epoch-mismatch",func(j *Job){j.Epoch=3}},
  {"target-exec-mismatch",func(j *Job){j.Exec="alien";j.Attempt="alien:0"}},
 }
 for _, c := range cases {a:=append([]Job(nil),next...);c.mutate(&a[0]);_,err:=recoverOutput(a,rest,old,old.Bitmap,ref);if err!=nil {t.Fatal(c.name,"expected old interface acceptance")};if guardedRecovery(a,rest,old,old.Bitmap,ref,2,"new"){t.Fatal(c.name,"guard admitted")};fmt.Printf("PROBE %s original=ACCEPT guard=REJECT\n",c.name)}
 full:=jobs(n,2,"new"); rs:=[]Reply{};for _,j:=range full {rs=append(rs,Reply{j,segment(j),0,os.Getpid()})};if !guardedAssemble(full,rs,ref,2,"new"){t.Fatal("valid assemble rejected")}
 for _,k:=range []int{0,1,7}{a:=append([]Job(nil),full...);b:=append([]Reply(nil),rs...);a[k].Exec="alien";a[k].Attempt=fmt.Sprintf("alien:%d",k);a[k].Epoch=3;b[k].Job=a[k];_,err:=assemble(a,b,ref);if err!=nil||guardedAssemble(a,b,ref,2,"new"){t.Fatal("mixed execution")};fmt.Printf("PROBE mixed-plan-%d original=ACCEPT guard=REJECT\n",k)}
 r:=rs[0];r.PID=os.Getpid()+1;if !verify(full[0],r,ref)||assignedReceipt(full[0],r,ref,os.Getpid()){t.Fatal("pid guard")};fmt.Println("PROBE worker-pid original=ACCEPT guard=REJECT")
 if !assignedReceipt(full[0],rs[0],ref,os.Getpid()){t.Fatal("valid assigned receipt")}
 fmt.Println("PASS: 10 interface probes + 3 positive guards; caller-scope checks only")
}
