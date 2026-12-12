'use strict';
const params=new URLSearchParams(location.search);
if(params.has('oidc_result')||params.has('oidc_error')||params.has('token')||location.hash.includes('oidc_')){params.set('full','1');location.replace('/login?'+params.toString()+location.hash)}
const form=document.getElementById('login-form'),button=document.getElementById('submit'),message=document.getElementById('message'),password=document.getElementById('password');
document.getElementById('reveal').addEventListener('click',event=>{const visible=password.type==='password';password.type=visible?'text':'password';event.currentTarget.textContent=visible?'隐藏':'显示';event.currentTarget.setAttribute('aria-label',visible?'隐藏密码':'显示密码')});
form.addEventListener('submit',async event=>{
 event.preventDefault();if(button.disabled)return;button.disabled=true;button.textContent='正在登录…';message.textContent='';
 try{
  const raw=document.getElementById('account').value.trim();
  // 学号登录:不含 @ 的输入按校园内部邮箱规则转换({学号}@knoworder.internal)。
  // 内部邮箱统一小写存储,故这里对学号做小写化,避免大小写不一致导致登录失败。
  const account=raw.includes('@')?raw:raw.toLowerCase()+'@knoworder.internal';
  const response=await fetch('/api/v1/auth/login',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({email:account,password:password.value}),signal:AbortSignal.timeout(30000)});
  const data=await response.json();if(!response.ok||!data.success||!data.user||!data.token)throw new Error(data.message||data.error?.message||'登录失败，请检查账号和密码');
  const user=data.user,tenant=data.active_tenant||data.tenant;
  // Match the main application's established session storage contract.
  const keys=['weknora_selected_tenant_id','weknora_selected_tenant_name','weknora_current_kb','weknora_knowledge_bases'];keys.forEach(key=>localStorage.removeItem(key));
  localStorage.setItem('weknora_user',JSON.stringify({...user,tenant_id:String(user.tenant_id??tenant?.id??'')}));
  localStorage.setItem('weknora_token',data.token);
  if(data.refresh_token)localStorage.setItem('weknora_refresh_token',data.refresh_token);else localStorage.removeItem('weknora_refresh_token');
  if(tenant)localStorage.setItem('weknora_tenant',JSON.stringify({...tenant,id:String(tenant.id),owner_id:user.id}));else localStorage.removeItem('weknora_tenant');
  localStorage.setItem('weknora_memberships',JSON.stringify(Array.isArray(data.memberships)?data.memberships:[]));
  if(tenant&&Number(tenant.id)!==Number(user.tenant_id)){localStorage.setItem('weknora_selected_tenant_id',String(tenant.id));localStorage.setItem('weknora_selected_tenant_name',tenant.name||'')}
  message.style.color='#426c53';message.textContent='登录成功，正在进入教学空间…';
  const invite=params.get('campus_invite');location.assign(invite?'/platform/campus?tab=join&invite='+encodeURIComponent(invite):'/platform/creatChat');
 }catch(error){message.textContent=error.name==='TimeoutError'?'连接超时，请检查网络后重试。':error.message||'连接失败，请稍后重试';button.disabled=false;button.textContent='登录'}
});

button.disabled=false; // ready only after the submit handler is installed
