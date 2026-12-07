#!/usr/bin/env python3
"""Separate memory diagnostic, deliberately not used for G3 wall/CPU comparisons.
Measure /proc/self/status VmHWM in an instrumented copy of the trial test,
and sample direct process-tree RSS. Shared pages are counted multiple times.
"""
import argparse, json, os, pathlib, random, re, shutil, statistics, subprocess, time
import g3_bench as b
P=pathlib.Path; HERE=P(__file__).resolve().parent

def status(pid):
 try:
  return {k:int(v) for k,v in re.findall(r'^(VmRSS|VmHWM):\s+(\d+)\s+kB',P(f'/proc/{pid}/status').read_text(),re.M)}
 except (FileNotFoundError,ProcessLookupError,PermissionError):return {}
def children(pid):
 # Some Linux builds omit /proc/PID/task/TID/children; inspect PPid instead.
 out=set()
 for q in P('/proc').iterdir():
  if not q.name.isdecimal():continue
  try:
   m=re.search(r'^PPid:\s+(\d+)$',(q/'status').read_text(),re.M)
   if m and int(m.group(1))==pid:out.add(int(q.name))
  except (FileNotFoundError,ProcessLookupError,PermissionError):pass
 return out

def main():
 ap=argparse.ArgumentParser();ap.add_argument('output',type=P);ap.add_argument('--blocks',type=int,default=5);ap.add_argument('--through',type=int);a=ap.parse_args();out=a.output.resolve();work=out.parent/(out.name+'-work');src=work/'src';lab=work/'lab';test=work/'trial.test';through=a.through or a.blocks
 assert 1<=through<=a.blocks<=10
 env={k:v for k,v in os.environ.items() if not k.startswith(('HDSCF_G3_','HDSCF_JOURNAL_','HDSCF_TEST_'))};env.update(GOTOOLCHAIN='local',GOPROXY='off',GOSUMDB='off',GOMAXPROCS='4')
 original=(HERE/'g3_bench_test.go').read_text();needle='end := g3Usage(t)';assert original.count(needle)==1
 patched=original.replace(needle,needle+'\n\tmem, me := os.ReadFile("/proc/self/status"); if me != nil { t.Fatal(me) }; for _, line := range strings.Split(string(mem), "\\n") { if strings.HasPrefix(line, "VmHWM:") { fmt.Println("G3_MEMORY_"+line) } }')
 cfg=dict(parent=b.PARENT,blocks=a.blocks,seed=b.SEED+1,source_sha256=b.sha(original.encode()),instrumented_sha256=b.sha(patched.encode()),groups=[list(x) for x in b.GROUPS],method='sample parent and PPid direct children RSS, with 1ms sleep plus scan time; observed sum double counts shared pages, not exact peak; parent VmHWM from new process before posttiming diagnostics; no timings used')
 if not out.exists():
  out.mkdir(parents=True);src.mkdir(parents=True)
  for f in list(HERE.glob('*.go'))+[HERE/'go.mod']:shutil.copyfile(f,src/f.name)
  (src/'g3_bench_test.go').write_text(patched);b.write(out/'protocol.json',cfg)
  subprocess.run(['go','build','-o',str(lab),'.'],cwd=src,env=env,check=True);subprocess.run(['go','test','-c','-o',str(test),'.'],cwd=src,env=env,check=True);(out/'memory.jsonl').touch()
  b.write(out/'build.json',dict(lab=b.sha(lab.read_bytes()),test=b.sha(test.read_bytes())))
 assert json.loads((out/'protocol.json').read_text())==cfg and json.loads((out/'build.json').read_text())==dict(lab=b.sha(lab.read_bytes()),test=b.sha(test.read_bytes()))
 rows=[json.loads(l) for l in (out/'memory.jsonl').read_text().splitlines()];assert len(rows)%len(b.GROUPS)==0 and not (out/'failure.json').exists();start=len(rows)//len(b.GROUPS);rng=random.Random(b.SEED+1)
 with (out/'memory.jsonl').open('a') as log:
  for block in range(through):
   order=b.GROUPS.copy();rng.shuffle(order)
   if block<start:continue
   for i,(kind,n,mode) in enumerate(order):
    d=work/f'{block:02d}-{i:02d}-{kind}-{n}-{mode}';e=dict(env,HDSCF_G3_DIR=str(d),HDSCF_G3_KIND=kind,HDSCF_G3_MODE=mode,HDSCF_G3_N=str(n),HDSCF_G3_BLOCK=str(block),HDSCF_G3_BIN=str(lab));p=subprocess.Popen([str(test),'-test.run=^TestG3Trial$','-test.count=1'],env=e,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
    peak=0;childpeak=0;seen=set();samples=0;deadline=time.monotonic()+90
    while p.poll() is None:
     st=status(p.pid);kids=children(p.pid);seen.update(kids);rs=[status(x).get('VmRSS',0) for x in kids];childpeak=max([childpeak]+rs);peak=max(peak,st.get('VmRSS',0)+sum(rs));samples+=1
     if time.monotonic()>deadline:p.kill();break
     time.sleep(.001)
    stdout,stderr=p.communicate()
    try:
     assert p.returncode==0,stdout+stderr;m=re.search(r'G3_MEMORY_VmHWM:\s+(\d+)\s+kB',stdout);assert m
     r=json.loads((d/'trial.json').read_text());b.check(r);b.numeric(d/'numeric.json',r)
     q=dict(kind=kind,n=n,mode=mode,block=block,parent_vmhwm_kib=int(m.group(1)),observed_tree_rss_sum_kib=peak,observed_max_child_rss_kib=childpeak,sample_count=samples,observed_child_pids=len(seen),original_rusage_self_kib=r['SelfMaxRSSKiB'],waited_child_rusage_kib=r['ChildMaxRSSKiB'],result_sha=r['ResultSHA'])
    except BaseException as ex:b.write(out/'failure.json',dict(trial=str(d),error=repr(ex)));raise
    rows.append(q);log.write(json.dumps(q,separators=(',',':'))+'\n');log.flush();shutil.rmtree(d)
   print('memory block',block+1,'rows',len(rows),flush=True)
 if through==a.blocks:
  outrows=[]
  for kind,n,mode in b.GROUPS:
   rr=[x for x in rows if (x['kind'],x['n'],x['mode'])==(kind,n,mode)];assert len(rr)==a.blocks
   outrows.append(dict(kind=kind,n=n,mode=mode,samples=len(rr),**{k:b.stats([x[k] for x in rr]) for k in ['parent_vmhwm_kib','observed_tree_rss_sum_kib','observed_max_child_rss_kib','sample_count','observed_child_pids','original_rusage_self_kib','waited_child_rusage_kib']}))
  b.write(out/'summary.json',dict(scope='separate diagnostic; sampled RSS not aggregate physical memory or exact tree peak',samples=len(rows),groups=outrows))
if __name__=='__main__':main()
