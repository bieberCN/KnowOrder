import {get,post,patch,del,postUpload,getDown} from '@/utils/request'
const base='/api/v1/campus'
export interface CampusRole{school_id:string;school_name:string;role:'academic'|'teacher'|'student'}
export interface CampusMe{user:{id:string;email:string;name:string};roles:CampusRole[];initialized:boolean;initialization_allowed:boolean}
export interface CampusClass{id:string;school_id:string;name:string;major:string;admission_year:number;program_version:string}
export interface CampusDepartment{id:string;school_id:string;name:string;code:string;major_count:number;class_count:number}
export interface CampusMajor{id:string;school_id:string;department_id:string;name:string;code:string}
export interface DepartmentInvite{id:string;type:string;class_ids:string[];max_uses:number;uses:number;expires_at:string;revoked:boolean;created_at:string}
export interface DepartmentInviteCreated{id:string;token:string;join_path:string;expires_at:string;class_ids:string[]}
export interface TeacherInvite{id:string;department_id:string;department_name:string;max_uses:number;uses:number;expires_at:string;revoked:boolean;created_at:string}
export interface TeacherInviteCreated{id:string;token:string;join_path:string;expires_at:string;department_id:string}
export interface CampusCourse{id:string;school_id:string;class_id:string;class_name:string;name:string;code:string;term:string;teacher_id:string;teacher_name:string;active:boolean;enrollment_status:string;major:string;admission_year:number;program_version:string}
export interface CampusLibrary{id:string;name:string;scope:'personal'|'course';owner_id:string;course_id:string;upstream_id?:string;can_manage:boolean;created_at:string}
export interface CampusFile{id:string;library_id:string;name:string;size:number;published:boolean;created_at:string}
export interface ImportError{row:number;student_no:string;name:string;message:string}
export interface ImportResult{total:number;success:number;failed:number;errors:ImportError[];created_ids?:string[]}
interface Envelope<T>{success:boolean;data:T;message?:string}
async function data<T>(p:Promise<any>):Promise<T>{const r=await p;if(!r.success)throw new Error(r.message||'操作未完成');return (r as Envelope<T>).data}
const query=(school:string)=>'?school_id='+encodeURIComponent(school)
export const campusAPI={
 me:()=>data<CampusMe>(get(base+'/me')),
 bootstrap:(name:string)=>data<any>(post(base+'/bootstrap',{name})),
 classes:(school:string)=>data<CampusClass[]>(get(base+'/classes'+query(school))),
 createClass:(value:Omit<CampusClass,'id'>)=>data<CampusClass>(post(base+'/classes',value)),
 classStudents:(classId:string)=>data<{user_id:string;name:string;email:string;student_no:string}[]>(get(base+'/classes/'+encodeURIComponent(classId)+'/students')),
 classGrades:(classId:string)=>data<any[]>(get(base+'/classes/'+encodeURIComponent(classId)+'/grades')),
  departments:(school:string)=>data<CampusDepartment[]>(get(base+'/departments'+query(school))),
  createDepartment:(value:{school_id:string;name:string;code:string})=>data<CampusDepartment>(post(base+'/departments',value)),
  majors:(school:string,departmentId?:string)=>data<CampusMajor[]>(get(base+'/majors'+query(school)+(departmentId?'&department_id='+encodeURIComponent(departmentId):''))),
  createMajor:(value:{school_id:string;department_id:string;name:string;code:string})=>data<CampusMajor>(post(base+'/majors',value)),
  departmentInvites:(departmentId:string)=>data<DepartmentInvite[]>(get(base+'/departments/'+encodeURIComponent(departmentId)+'/invites')),
  createDepartmentInvite:(departmentId:string,value:{class_ids?:string[];valid_days:number;max_uses:number})=>data<DepartmentInviteCreated>(post(base+'/departments/'+encodeURIComponent(departmentId)+'/invites',value)),
  teacherInvites:(school:string)=>data<TeacherInvite[]>(get(base+'/teacher-invites'+query(school))),
  createTeacherInvite:(school:string,value:{department_id?:string;valid_days:number;max_uses:number})=>data<TeacherInviteCreated>(post(base+'/teacher-invites'+query(school),value)),
 roles:(school:string)=>data<any[]>(get(base+'/roles'+query(school))),
 searchUsers:(school:string,q:string)=>data<any[]>(get(base+'/directory'+query(school)+'&q='+encodeURIComponent(q))),
 grantRole:(school_id:string,user_id:string,role:string)=>data<any>(post(base+'/roles',{school_id,user_id,role})),
 revokeRole:(school:string,user:string,role:string)=>data<any>(del(base+'/roles/'+encodeURIComponent(user)+'/'+encodeURIComponent(role)+query(school))),
 courses:()=>data<CampusCourse[]>(get(base+'/courses')),
 createCourse:(value:any)=>data<CampusCourse>(post(base+'/courses',value)),
 schedules:()=>data<any[]>(get(base+'/me/schedules')),
 createSchedule:(courseId:string,value:any)=>data<any>(post(base+'/courses/'+encodeURIComponent(courseId)+'/schedules',value)),
 course:(id:string)=>data<{course:CampusCourse;can_manage:boolean;can_read:boolean}>(get(base+'/courses/'+id)),
 members:(id:string)=>data<any[]>(get(base+'/courses/'+id+'/members')),
 reviewMember:(id:string,user:string,status:string)=>data<any>(patch(base+'/courses/'+id+'/members/'+user,{status})),
 invites:(id:string)=>data<any[]>(get(base+'/courses/'+id+'/invites')),
 invite:(id:string,value:any)=>data<{id:string;token:string;join_path:string;expires_at:string}>(post(base+'/courses/'+id+'/invites',value)),
 revokeInvite:(course:string,id:string)=>data<any>(del(base+'/courses/'+course+'/invites/'+id)),
 join:(value:{token:string;student_no:string;real_name:string})=>data<any>(post(base+'/join',value)),
 libraries:(course?:string)=>data<CampusLibrary[]>(get(base+'/libraries'+(course?'?course_id='+encodeURIComponent(course):''))),
 createLibrary:(value:{name:string;scope:'personal'|'course';course_id?:string})=>data<CampusLibrary>(post(base+'/libraries',value)),
 files:(id:string)=>data<{library:CampusLibrary;files:CampusFile[]}>(get(base+'/libraries/'+id+'/files')),
 upload:(id:string,file:File)=>{const form=new FormData();form.append('file',file);return data<CampusFile>(postUpload(base+'/libraries/'+id+'/files',form))},
 publish:(id:string,published:boolean)=>data<any>(patch(base+'/files/'+id,{published})),
 download:(id:string)=>getDown(base+'/files/'+id+'/download'),
 audit:(school:string)=>data<any[]>(get(base+'/audit'+query(school))),
 importStudents:(school:string,file:File,classId?:string)=>{const form=new FormData();form.append('file',file);if(classId)form.append('class_id',classId);return data<ImportResult>(postUpload(base+'/students/import'+query(school),form))},
}
