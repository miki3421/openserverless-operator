package controller

import (
 "context"
 "encoding/pem"
 "fmt"
 "net/http"
 "net/http/httptest"
 "reflect"
 "sync/atomic"
 "testing"

 "github.com/go-logr/logr"
 apps "k8s.io/api/apps/v1"
 core "k8s.io/api/core/v1"
 storage "k8s.io/api/storage/v1"
 batch "k8s.io/api/batch/v1"
 apierrors "k8s.io/apimachinery/pkg/api/errors"
 "k8s.io/apimachinery/pkg/api/meta"
 metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
 "k8s.io/apimachinery/pkg/api/resource"
 "k8s.io/apimachinery/pkg/runtime"
 "k8s.io/apimachinery/pkg/runtime/schema"
 "k8s.io/apimachinery/pkg/types"
 "k8s.io/client-go/rest"
 "k8s.io/client-go/tools/record"
 pg "reactive-tech.io/kubegres/api/v1"
 ownerctx "reactive-tech.io/kubegres/internal/controller/ctx"
 ctrl "sigs.k8s.io/controller-runtime"
 "sigs.k8s.io/controller-runtime/pkg/client"
 "sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func qualificationScheme(t *testing.T)*runtime.Scheme {
 t.Helper();s:=runtime.NewScheme()
 for _,add:=range []func(*runtime.Scheme)error{pg.AddToScheme,core.AddToScheme,apps.AddToScheme,storage.AddToScheme,batch.AddToScheme}{if err:=add(s);err!=nil{t.Fatal(err)}}
 return s
}

func TestADVPatchedKubernetesHTTP2ReadAndRefusal(t *testing.T){
 scheme:=qualificationScheme(t);var denied atomic.Bool;var calls atomic.Int32
 server:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  calls.Add(1)
  if r.ProtoMajor!=2{t.Errorf("expected HTTP2, got %s",r.Proto)}
  if r.Method!="GET"||r.URL.Path!="/apis/kubegres.reactive-tech.io/v1/namespaces/qual/kubegres/pg"{t.Errorf("unexpected bounded request %s %s",r.Method,r.URL.Path)}
  w.Header().Set("Content-Type","application/json")
  if denied.Load(){w.WriteHeader(403);fmt.Fprint(w,`{"apiVersion":"v1","kind":"Status","status":"Failure","reason":"Forbidden","code":403}`);return}
  fmt.Fprint(w,`{"apiVersion":"kubegres.reactive-tech.io/v1","kind":"Kubegres","metadata":{"name":"pg","namespace":"qual","uid":"qualification-pg","resourceVersion":"1"},"spec":{"replicas":1,"image":"postgres:18.6"}}`)
 }))
 server.EnableHTTP2=true;server.StartTLS();defer server.Close()
 rm:=meta.NewDefaultRESTMapper([]schema.GroupVersion{pg.GroupVersion})
 rm.AddSpecific(pg.GroupVersion.WithKind("Kubegres"),pg.GroupVersion.WithResource("kubegres"),pg.GroupVersion.WithResource("kubegres"),meta.RESTScopeNamespace)
 cfg:=&rest.Config{Host:server.URL,TLSClientConfig:rest.TLSClientConfig{CAData:pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:server.Certificate().Raw})}}
 c,err:=client.New(cfg,client.Options{Scheme:scheme,Mapper:rm});if err!=nil{t.Fatal(err)}
 var got pg.Kubegres
 if err=c.Get(context.Background(),types.NamespacedName{Name:"pg",Namespace:"qual"},&got);err!=nil{t.Fatal(err)}
 if got.Spec.Image!="postgres:18.6"||got.UID!="qualification-pg"||got.Spec.Replicas==nil||*got.Spec.Replicas!=1{t.Fatal("identity/spec decode mismatch")}
 denied.Store(true)
 if err=c.Get(context.Background(),types.NamespacedName{Name:"pg",Namespace:"qual"},&got);!apierrors.IsForbidden(err){t.Fatalf("expected explicit forbidden, got %v",err)}
 if calls.Load()!=2{t.Fatalf("unexpected request replay: %d",calls.Load())}
}

func TestADVReconcileMissingAndFirstPrimaryPreservesOtherPVC(t *testing.T){
 s:=qualificationScheme(t);one:=int32(1);scname:="qual-storage"
 object:=&pg.Kubegres{ObjectMeta:metav1.ObjectMeta{Name:"pg",Namespace:"qual",UID:"qualification-pg",ResourceVersion:"1"},Spec:pg.KubegresSpec{Replicas:&one,Image:"postgres:18.6",Env:[]core.EnvVar{{Name:"POSTGRES_PASSWORD",Value:"synthetic-qualification"},{Name:"POSTGRES_REPLICATION_PASSWORD",Value:"synthetic-qualification"}},Database:pg.KubegresDatabase{Size:"1Gi",StorageClassName:&scname}}}
 protected:=&core.PersistentVolumeClaim{ObjectMeta:metav1.ObjectMeta{Name:"protected",Namespace:"other",UID:"preserve-pvc",ResourceVersion:"1"},Spec:core.PersistentVolumeClaimSpec{AccessModes:[]core.PersistentVolumeAccessMode{core.ReadWriteOnce},Resources:core.ResourceRequirements{Requests:core.ResourceList{core.ResourceStorage:resource.MustParse("1Gi")}}}}
 builder:=fake.NewClientBuilder().WithScheme(s).WithObjects(object,protected,&storage.StorageClass{ObjectMeta:metav1.ObjectMeta{Name:scname},Provisioner:"qualification.invalid/static"}).WithStatusSubresource(object)
 index:=func(o client.Object)[]string{if owner:=metav1.GetControllerOf(o);owner!=nil{return []string{owner.Name}};return nil}
 builder=builder.WithIndex(&apps.StatefulSet{},ownerctx.DeploymentOwnerKey,index).WithIndex(&core.Service{},ownerctx.DeploymentOwnerKey,index)
 c:=builder.Build();r:=KubegresReconciler{Client:c,Scheme:s,Logger:logr.Discard(),Recorder:record.NewFakeRecorder(200)}
 if _,err:=r.Reconcile(context.Background(),ctrl.Request{NamespacedName:types.NamespacedName{Name:"absent",Namespace:"qual"}});err!=nil{t.Fatal(err)}
 for i:=0;i<3;i++{if _,err:=r.Reconcile(context.Background(),ctrl.Request{NamespacedName:types.NamespacedName{Name:"pg",Namespace:"qual"}});err!=nil{t.Fatal(err)}}
 var sets apps.StatefulSetList
 if err:=c.List(context.Background(),&sets,client.InNamespace("qual"));err!=nil{t.Fatal(err)}
 if len(sets.Items)!=1{t.Fatalf("expected one primary after repeated reconciliation, got %d",len(sets.Items))}
 sts:=sets.Items[0];owner:=metav1.GetControllerOf(&sts)
 if owner==nil||owner.UID!=object.UID||sts.Spec.Template.Spec.Containers[0].Image!="postgres:18.6"||len(sts.Spec.VolumeClaimTemplates)!=1{t.Fatal("primary ownership/image/storage template changed")}
 if sts.Spec.VolumeClaimTemplates[0].Spec.Resources.Requests.Storage().String()!="1Gi"{t.Fatal("storage size changed")}
 var got core.PersistentVolumeClaim
 if err:=c.Get(context.Background(),types.NamespacedName{Name:protected.Name,Namespace:protected.Namespace},&got);err!=nil{t.Fatal(err)}
 if !reflect.DeepEqual(got.Spec,protected.Spec)||got.UID!=protected.UID{t.Fatal("unrelated PVC changed")}
}
