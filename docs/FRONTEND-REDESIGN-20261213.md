# KnowOrder 前端重设计（2026-12-13）

## 设计方向

采用用户指定的 frontend-design 原则：https://agenticskills.io/skills/frontend-design 。

对象是学校真实教学与学习工作流。配色为学校红 #AC272A、导航蓝 #182B42、正文蓝 #26374A、工作区灰 #F3F5F8、白色 #FFFFFF、分隔线 #DFE5ED。中文标题用系统宋体衬线字体，正文用系统中文无衬线字体，不加载外部字体。

布局为固定侧栏、顶部路径、课程主区域和紧凑事务栏。宋体课程引导区是主要视觉特征，其余区域服务于操作。已复核并取消原设计中的虚构统计、装饰渐变课程封面、无效搜索框与通知红点。

## 实现范围

- 校园专属导航；按已授权身份提供入口，手机使用可收起导航。
- 首页真实课程数据和空状态；快捷入口连接真实考试、个人资料及教学工具。
- 恢复真实行政班、建课、邀请、审核、课程文件和身份授权界面。
- 课程列表和详情共用校园业务组件，恢复正确的 /platform/campus 路径。
- 登录页沿用成熟的账号、注册、邀请与 OIDC 流程，重新设计展示区和表单。
- 保留原 AI 教学工作台，校园页面不再误显示教学右侧栏。
- 不兼容的 Professional 原型移到 frontend/design-archive，退出生产源码目录。
- 修复 Axios 类型导入、主布局错误 Store 调用及学生校园子路由被误拦截的问题。

## 版本与回滚

源代码备份：.runtime/backups/redesign-20261213/source-before.tgz。
旧前端目录：.runtime/backups/redesign-20261213/previous-root.txt。
候选发布目录：.runtime/releases/redesign-20261213/html。

新发布只切换前端静态资源，不修改校园业务数据库或重建后端服务。

## 边界

本次为前端重设计，不宣称完成验证码后端联动、批量导入后端验收、考试离线保存修复、学分或课表业务。真实模型调用质量仍需另行验收。

## 国内访问与最终修正

- 国内入口：http://121.43.245.70/login 。阿里云直接保存静态文件，API 经校验证书的 HTTPS 回源 AWS，未迁移数据库。
- 登录首屏改为独立 HTML/CSS/JS，不下载主应用包。邮箱登录使用原认证接口和原会话存储契约；邀请注册和其他登录方式保留完整应用入口。
- 手工拆包方案在浏览器中触发依赖顺序错误，最终改用 Rollup 自动拆分。Vite 打包成功不能替代浏览器运行验证。
- 校园页面移除 WeKnora 新手引导弹层；侧栏保留学校校徽。
- 桌面 Chrome 已通过国内 IP 实际登录、课程、考试和个人库导航；390px 手机首页与个人库无横向溢出，导航抽屉可用。未创建课程、答卷或角色授权。
- 检查时国内登录 HTML 响应约 57ms，压缩 CSS 约 64ms；这是当前网络下单次 HTTP 请求数据，不代表所有地区首屏耗时。
- 国内上游匿名校园 API 返回 401，符合预期；反向代理保持 TLS 证书校验，证书链深度设为 3。
- 最终发布目录以服务器 .runtime/frontend-current 链接与阿里云 /srv/knoworder/current 为准。

国内 Nginx 备份：/srv/knoworder/backups/knoworder-before-20261213.conf。
AWS Nginx 备份：.runtime/backups/redesign-20261213/nginx.before.template。
