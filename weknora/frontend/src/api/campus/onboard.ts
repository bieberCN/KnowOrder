import {get,post} from '@/utils/request'
const base='/api/v1/campus'

// 邀请开通(免登录):未登录用户凭邀请码自助开户。
// 登录态下 axios 也会带 Authorization,但不影响;页面本身不要求登录。

export interface OnboardOption{id:string;name:string}
export interface OnboardPreview{
  type:string             // department | course | teacher
  status:string           // valid | expired | revoked | exhausted
  school_name?:string
  department_name?:string
  department_id?:string   // teacher:邀请限定的院系(存在时表单应预选)
  course_name?:string
  classes?:OnboardOption[]      // department:可选班级(邀请范围内)
  departments?:OnboardOption[]  // teacher:可选院系(该校)
}
export interface OnboardResult{
  email:string      // 内部邮箱,即 {学号/工号}@knoworder.internal
  username:string   // 学号或工号
  role:string
  school_id:string
}
export interface OnboardPayload{
  token:string
  student_no?:string
  teacher_no?:string
  class_id?:string
  department_id?:string
  real_name:string
  phone:string
  password:string
}
interface Envelope<T>{success:boolean;data:T;message?:string}
async function data<T>(p:Promise<any>):Promise<T>{
  const r=await p
  if(!r.success)throw new Error(r.message||'操作未完成')
  return (r as Envelope<T>).data
}
export const onboardAPI={
  preview:(invite:string)=>data<OnboardPreview>(get(base+'/onboard/preview?invite='+encodeURIComponent(invite))),
  onboard:(value:OnboardPayload)=>data<OnboardResult>(post(base+'/onboard',value)),
}
