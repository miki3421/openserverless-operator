"""Opt-in, isolated FerretDB parent-to-candidate retained-data smoke test."""
from pathlib import Path
import json,os,secrets,subprocess,sys,time,uuid
if len(sys.argv)!=3:raise SystemExit('usage: native_ferretdb_fixedversion_smoke.py OUTPUT_JSON CLIENT_BINARY')
out=Path(sys.argv[1]);client=Path(sys.argv[2]);root=out.parent
root.mkdir(parents=True,exist_ok=True)
if not client.is_file():raise SystemExit('missing MongoDB smoke client binary')
key=uuid.uuid4().hex[:12];owner='adv-ferret-smoke-'+key
network='adv-ferret-net-'+key;volume='adv-ferret-pg-'+key
password=secrets.token_urlsafe(24)
pg='adv-ferret-pg-'+key
images={'parent':os.environ.get('ADV_FERRET_PARENT','localhost/adv-ferretdb-parent:20261128-f26cdb07433c'),
        'candidate':os.environ.get('ADV_FERRET_CANDIDATE','localhost/adv-ferretdb:20261128-go1.25.7-pgx5.13')}
postgres_image=os.environ.get('ADV_FERRET_POSTGRES','localhost/adv-postgres:20261128-perl-u4-gosu-go1.24.13')
created=[];report={'schema':'adv.ferretdb-retained-data-smoke/v1','images':images,'postgres_image':postgres_image,'checks':{},'live_data_used':False}
def cmd(args,check=True,env=None,timeout=30):
 p=subprocess.run(['docker',*args],capture_output=True,text=True,env=env,timeout=timeout)
 if check and p.returncode:raise RuntimeError('docker '+args[0]+': '+p.stderr[-1000:])
 return p
try:
 cmd(['network','create','--label','adv.security.owner='+owner,network])
 cmd(['volume','create','--label','adv.security.owner='+owner,'--name',volume])
 cmd(['run','-d','--pull=never','--name',pg,'--label','adv.security.owner='+owner,
      '--network',network,'--network-alias','pg','--mount','type=volume,src='+volume+',dst=/var/lib/postgresql',
      '--tmpfs','/var/run/postgresql:rw,uid=999,gid=999,mode=3775',
      '-e','POSTGRES_PASSWORD='+password,
      postgres_image])
 created.append(pg)
 deadline=time.monotonic()+45
 while time.monotonic()<deadline:
  if cmd(['exec',pg,'pg_isready','-U','postgres'],check=False).returncode==0:break
  time.sleep(.3)
 else:raise RuntimeError('isolated PostgreSQL did not start')
 for role,image in images.items():
  name='adv-ferret-'+role+'-'+key
  cmd(['run','-d','--pull=never','--name',name,'--label','adv.security.owner='+owner,
       '--network',network,'-p','127.0.0.1::27017','--tmpfs','/state:rw,uid=65534,gid=65534,mode=700',
       '-e','FERRETDB_POSTGRESQL_URL=postgres://postgres:'+password+'@pg:5432/postgres?sslmode=disable',image])
  created.append(name)
  port=cmd(['port',name,'27017/tcp']).stdout.strip().rsplit(':',1)[-1]
  env={**os.environ,'FERRET_TEST_URL':'mongodb://127.0.0.1:'+port+'/?directConnection=true'}
  deadline=time.monotonic()+40;last=None
  while time.monotonic()<deadline:
   p=subprocess.run([str(client),'seed' if role=='parent' else 'verify',key],env=env,capture_output=True,text=True,timeout=20)
   if p.returncode==0:report['checks'][role]=p.stdout.strip();break
   last=p.stderr[-500:];time.sleep(.5)
  else:raise RuntimeError(role+' MongoDB smoke failed: '+str(last))
  (root/(name+'.log')).write_text((lambda p:(p.stdout+p.stderr)[-10000:])(cmd(['logs',name],check=False)))
  cmd(['stop','-t','5',name]);cmd(['rm',name]);created.remove(name)
 report['success']=True;print('parent seed and candidate retained-data verification passed')
finally:
 for name in created:
  p=cmd(['inspect',name],check=False)
  if p.returncode==0 and json.loads(p.stdout)[0]['Config'].get('Labels',{}).get('adv.security.owner')==owner:
   (root/(name+'.log')).write_text((lambda p:(p.stdout+p.stderr)[-10000:])(cmd(['logs',name],check=False)))
   cmd(['rm','-f',name])
 p=cmd(['volume','inspect',volume],check=False)
 if p.returncode==0 and json.loads(p.stdout)[0]['Labels'].get('adv.security.owner')==owner:cmd(['volume','rm',volume])
 p=cmd(['network','inspect',network],check=False)
 if p.returncode==0 and json.loads(p.stdout)[0]['Labels'].get('adv.security.owner')==owner:cmd(['network','rm',network])
 report['isolated_resources_removed']=True
 out.write_text(json.dumps(report,indent=2)+'\n')
