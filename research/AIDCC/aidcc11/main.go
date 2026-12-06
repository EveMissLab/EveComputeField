// AIDCC-11: local-only research experiment, not a general execution service.
package main

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "math"
 "math/big"
 "os"
 "os/exec"
 "runtime"
 "sync"
 "time"
 "github.com/EveMissLab/EveComputeField/internal/field"
)
const maxN=1000000
const maxWire=16<<20
var modes=[]string{"loop","formula","field-serial","field-parallel","field-process"}
type intent struct{ N,K int; Mode string }
type result struct{ Parts []int64; Total int64; Children,Distinct,Wire int; ChildCPU int64 }
func bounds(n,k,j int)(int,int){return j*n/k,(j+1)*n/k}
func valid(q intent)bool{
 if q.N<1||q.N>maxN||q.K<1||q.K>4||q.K>q.N{return false}
 for _,m:=range append(append([]string{},modes...),"auto"){if q.Mode==m{return true}};return false
}
func prefix(n int)int64{return int64(n)*int64(n-1)/2}
func oracle(lo,hi int)int64{return new(big.Int).Quo(new(big.Int).Mul(big.NewInt(int64(hi-lo)),big.NewInt(int64(lo+hi-1))),big.NewInt(2)).Int64()}
func verify(q intent,r result)error{
 if len(r.Parts)!=q.K{return errors.New("missing shard")};var total int64
 for j,v:=range r.Parts{lo,hi:=bounds(q.N,q.K,j);if v!=oracle(lo,hi){return errors.New("shard mismatch")};total+=v}
 if r.Total!=total||r.Total!=oracle(0,q.N){return errors.New("global mismatch")};return nil
}
func makeSpec(q intent)field.Spec{
 spec:=field.Spec{Version:field.ProtocolVersion,FieldID:"aidcc11",UnitCount:q.K,Domains:[]field.MemoryDomain{}};deps:=[]string{}
 for j:=0;j<q.K;j++{lo,hi:=bounds(q.N,q.K,j);inputs:=make([]float64,hi-lo);for i:=range inputs{inputs[i]=float64(lo+i)};id:=fmt.Sprintf("part-%d",j);node:="local";if q.Mode=="field-process"{node="child"};spec.Tasks=append(spec.Tasks,field.Task{ID:id,Op:"sum",Inputs:inputs,Node:node});deps=append(deps,id)}
 spec.Tasks=append(spec.Tasks,field.Task{ID:"result",Op:"sum",DependsOn:deps,Node:"local"});return spec
}
type workerReply struct{Value float64; PID int}
type processExecutor struct{mu sync.Mutex; children,wire int; cpu int64; pids map[int]bool}
func decodeOne(b []byte,dst any)error{d:=json.NewDecoder(bytes.NewReader(b));d.DisallowUnknownFields();if err:=d.Decode(dst);err!=nil{return err};var extra any;if d.Decode(&extra)!=io.EOF{return errors.New("trailing data")};return nil}
func (p *processExecutor)Execute(ctx context.Context,op string,inputs []float64)(float64,error){
 if op!="sum"||len(inputs)<1||len(inputs)>maxN{return 0,errors.New("unsupported worker input")};data,err:=json.Marshal(inputs);if err!=nil||len(data)>maxWire{return 0,errors.New("wire limit")}
 exe,err:=os.Executable();if err!=nil{return 0,err};cmd:=exec.CommandContext(ctx,exe,"worker");cmd.Stdin=bytes.NewReader(data);out,err:=cmd.Output();if err!=nil{return 0,err};if len(out)>256{return 0,errors.New("reply limit")}
 var reply workerReply;if err:=decodeOne(out,&reply);err!=nil{return 0,err};if reply.PID<=0||reply.PID==os.Getpid()||cmd.Process==nil||reply.PID!=cmd.Process.Pid||math.IsNaN(reply.Value)||math.IsInf(reply.Value,0){return 0,errors.New("invalid child receipt")}
 p.mu.Lock();p.children++;p.wire+=len(data)+len(out);p.cpu+=int64(cmd.ProcessState.UserTime()+cmd.ProcessState.SystemTime());p.pids[reply.PID]=true;p.mu.Unlock();return reply.Value,nil
}
func worker()error{
 data,err:=io.ReadAll(io.LimitReader(os.Stdin,maxWire+1));if err!=nil||len(data)>maxWire{return errors.New("wire limit")};var inputs []float64;if err:=decodeOne(data,&inputs);err!=nil{return err};if len(inputs)<1||len(inputs)>maxN{return errors.New("size")}
 for _,v:=range inputs{if v<0||v>=maxN||v!=math.Trunc(v){return errors.New("integer domain")}}
 v,err:=(field.LocalExecutor{}).Execute(context.Background(),"sum",inputs);if err!=nil{return err};return json.NewEncoder(os.Stdout).Encode(workerReply{v,os.Getpid()})
}
func run(ctx context.Context,proposal,approved intent)(result,error){
 var r result;if !valid(approved)||proposal!=approved{return r,errors.New("admission rejected")};q:=approved;if q.Mode=="auto"{q.Mode="formula"};if err:=ctx.Err();err!=nil{return r,err};r.Parts=make([]int64,q.K)
 if q.Mode=="loop"||q.Mode=="formula"{for j:=range r.Parts{lo,hi:=bounds(q.N,q.K,j);if q.Mode=="formula"{r.Parts[j]=prefix(hi)-prefix(lo)}else{for i:=lo;i<hi;i++{r.Parts[j]+=int64(i)}};r.Total+=r.Parts[j]}}else{
 spec:=makeSpec(q);state,err:=field.NewState(spec);if err!=nil{return result{},err};p:=&processExecutor{pids:map[int]bool{}};ex:=map[string]field.Executor{"local":field.LocalExecutor{},"child":p};parallel:=q.K;if q.Mode=="field-serial"{parallel=1}
 report,err:=field.ExecuteRun(ctx,spec,state,ex,parallel);if err!=nil{return result{},err};if report.Epoch!=1||report.TaskCount!=q.K+1||report.Layers!=2||len(report.Results)!=q.K+1{return result{},errors.New("report shape")}
 for j:=range r.Parts{v,ok:=report.Results[fmt.Sprintf("part-%d",j)];if !ok||v<0||v>float64(prefix(maxN))||v!=math.Trunc(v){return result{},errors.New("bad part")};r.Parts[j]=int64(v)}
 v,ok:=report.Results["result"];if !ok||v<0||v>float64(prefix(maxN))||v!=math.Trunc(v){return result{},errors.New("bad total")};r.Total=int64(v);r.Children=p.children;r.Distinct=len(p.pids);r.Wire=p.wire;r.ChildCPU=p.cpu
 if q.Mode=="field-process"&&(p.children!=q.K||len(p.pids)!=q.K){return result{},errors.New("missing distinct child process")}}
 if err:=ctx.Err();err!=nil{return result{},err};if err:=verify(q,r);err!=nil{return result{},err};return r,nil
}
func check(q intent)(result,error){ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel();return run(ctx,q,q)}
func selftest()error{
 pos,neg:=0,0
 for _,n:=range []int{1,2,17,256,1000,100000}{for _,m:=range append(append([]string{},modes...),"auto"){k:=4;if n<k{k=n};q:=intent{n,k,m};r,err:=check(q);if err!=nil{return err};if r.Total!=prefix(n){return errors.New("test total")};pos++}}
 for _,q:=range []intent{{0,1,"loop"},{maxN+1,1,"loop"},{10,0,"loop"},{2,3,"loop"},{20,5,"field-process"},{20,2,"shell"}}{if _,err:=check(q);err==nil{return errors.New("accepted invalid")};neg++}
 q:=intent{20,2,"field-serial"};if _,err:=run(context.Background(),intent{19,2,"field-serial"},q);err==nil{return errors.New("intent mismatch")};neg++
 for _,r:=range []result{{Parts:[]int64{45,144},Total:189},{Parts:[]int64{45},Total:45}}{if verify(q,r)==nil{return errors.New("bad result accepted")};neg++}
 ctx,cancel:=context.WithCancel(context.Background());cancel();if _,err:=run(ctx,q,q);err==nil{return errors.New("cancelled request accepted")};neg++
 spec:=makeSpec(q);s,err:=field.NewState(spec);if err!=nil{return err};if _,err=field.ExecuteRun(context.Background(),spec,s,map[string]field.Executor{},1);err==nil||s.Epoch!=0||len(s.Results)!=0{return errors.New("runtime failure mutated state")};neg++
 spec.Tasks[0].Op="shell";if spec.Validate()==nil{return errors.New("illegal op accepted")};neg++
 p:=&processExecutor{pids:map[int]bool{}};if _,err=p.Execute(context.Background(),"mul",[]float64{2});err==nil{return errors.New("illegal child op")};neg++
 return json.NewEncoder(os.Stdout).Encode(map[string]int{"positive":pos,"negative":neg,"total":pos+neg})
}
func bench()error{
 enc:=json.NewEncoder(os.Stdout)
 for _,n:=range []int{1000,100000,1000000}{for _,m:=range modes{if _,err:=check(intent{n,4,m});err!=nil{return err}}
 for rep:=0;rep<7;rep++{for i:=range modes{m:=modes[(i+rep)%len(modes)];q:=intent{n,4,m};runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before);t:=time.Now();r,err:=check(q);wall:=time.Since(t).Nanoseconds();runtime.ReadMemStats(&after);if err!=nil{return err}
 // Compact receipt: n,k,mode,repetition,wall_ns,parent_alloc_bytes,total,children,distinct,wire_bytes,child_cpu_ns.
 if err=enc.Encode([]any{n,4,m,rep,wall,after.TotalAlloc-before.TotalAlloc,r.Total,r.Children,r.Distinct,r.Wire,r.ChildCPU});err!=nil{return err}}}};return nil
}
func main(){runtime.GOMAXPROCS(4);var err error;if len(os.Args)!=2{err=errors.New("usage: aidcc11 selftest|bench|worker")}else{switch os.Args[1]{case "worker":err=worker();case "selftest":err=selftest();case "bench":err=bench();default:err=errors.New("unknown command")}};if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}
