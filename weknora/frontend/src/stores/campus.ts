import {defineStore} from 'pinia'
import {ref,computed,watch} from 'vue'
import {useAuthStore} from './auth'
import {campusAPI,type CampusMe} from '@/api/campus'
export type CampusPortal='academic'|'teacher'|'student'
export const useCampusStore=defineStore('campus',()=>{
 const auth=useAuthStore(),me=ref<CampusMe|null>(null),loaded=ref(false),error=ref(''),portal=ref<CampusPortal>('student'),schoolId=ref('')
 let pending:Promise<void>|null=null,epoch=0
 const roles=computed(()=>me.value?.roles||[])
 const availablePortals=computed(()=>['academic','teacher','student'].filter(r=>roles.value.some(x=>x.role===r&&x.school_id===schoolId.value)) as CampusPortal[])
 const canUseTeachingTools=computed(()=>auth.isSystemAdmin||roles.value.some(r=>r.role==='teacher'||r.role==='academic'))
 const schoolName=computed(()=>roles.value.find(r=>r.school_id===schoolId.value)?.school_name||'湘潭理工学院')
 function choose(role:CampusPortal){if(!availablePortals.value.includes(role))return;portal.value=role;try{localStorage.setItem('knoworder-campus-portal:'+auth.user?.id,role)}catch{}}
 async function load(force=false){if(loaded.value&&!force)return;if(pending)return pending;const owner=auth.user?.id,version=epoch;error.value='';pending=(async()=>{try{const result=await campusAPI.me();if(owner!==auth.user?.id||version!==epoch)return;me.value=result;schoolId.value=roles.value.some(r=>r.school_id===schoolId.value)?schoolId.value:roles.value[0]?.school_id||'';let saved='';try{saved=localStorage.getItem('knoworder-campus-portal:'+owner)||''}catch{};portal.value=availablePortals.value.includes(saved as CampusPortal)?saved as CampusPortal:availablePortals.value[0]||'student';loaded.value=true}catch(e:any){if(version===epoch){error.value=e?.message||'校园服务暂不可用，请重试';loaded.value=false}throw e}finally{if(version===epoch)pending=null}})();return pending}
 watch(()=>auth.user?.id,()=>{epoch++;me.value=null;loaded.value=false;schoolId.value='';portal.value='student';pending=null;error.value=''})
 return {me,loaded,error,portal,schoolId,roles,schoolName,availablePortals,canUseTeachingTools,choose,load}
})
