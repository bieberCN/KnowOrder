export type CampusScenarioId = 'course' | 'research' | 'campus'
export interface CampusScenario {
  id: CampusScenarioId
  title: string
  name: string
  description: string
  examples: string
}

export function campusScenarios(locale: string): CampusScenario[] {
  return locale.startsWith('zh') ? [
    { id: 'course', title: '课程学习', name: '我的课程资料库',
      description: '整理同一门课程的教学大纲、课件、阅读材料和学习笔记。回答时引用原文，区分不同学期与课程版本；资料未覆盖的问题明确说明，不编造课程要求。',
      examples: '教学大纲 · 课件讲义 · 阅读材料 · 学习笔记' },
    { id: 'research', title: '科研文献', name: '我的课题文献库',
      description: '整理课题相关论文、阅读笔记与研究方案。比较研究问题、方法与结论，保留作者、年份和原文出处；区分文献结论与个人推测，不生成虚假引用。',
      examples: '论文全文 · 阅读笔记 · 研究方案 · 方法资料' },
    { id: 'campus', title: '校务指南', name: '校园办事资料库',
      description: '整理学校公开通知、规章制度和办事指南。回答时标明发布部门、适用对象、日期和原文依据；不同版本冲突时提示核实，以学校最新正式通知为准。',
      examples: '公开通知 · 培养方案 · 办事指南 · 规章制度' },
  ] : [
    { id: 'course', title: 'Course learning', name: 'My course library',
      description: 'Organize syllabi, slides, readings and study notes for one course. Cite original sources, distinguish terms and versions, and state when materials do not support an answer.',
      examples: 'Syllabi · Slides · Readings · Study notes' },
    { id: 'research', title: 'Research literature', name: 'My research library',
      description: 'Organize papers, reading notes and research plans. Compare research questions, methods and findings with author, year and source references. Separate findings from speculation; never fabricate citations.',
      examples: 'Papers · Reading notes · Research plans · Methods' },
    { id: 'campus', title: 'Campus guidance', name: 'Campus guidance library',
      description: 'Organize public university notices, policies and service guides. Cite the issuing department, audience, date and original source. Flag version conflicts and verify against the latest official notice.',
      examples: 'Public notices · Program requirements · Guides · Policies' },
  ]
}

// Only seed editable metadata. This does not configure prompts, access, tags or models.
export function applyCampusScenario<T extends { name: string; description: string }>(
  form: T, scenario: CampusScenario, previous?: CampusScenario,
): T {
  return {
    ...form,
    name: !form.name.trim() || form.name === previous?.name ? scenario.name : form.name,
    description: !form.description.trim() || form.description === previous?.description
      ? scenario.description : form.description,
  }
}
