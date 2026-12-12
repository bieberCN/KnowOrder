import assert from 'node:assert/strict'
import test from 'node:test'
import { applyCampusScenario, campusScenarios } from './campus'

test('templates seed only name and purpose, preserving processing and permissions', () => {
  const form = { name: '', description: '', sharing: 'private', modelConfig: { llmModelId: 'existing' } }
  const seeded = applyCampusScenario(form, campusScenarios('zh-CN')[0]!)
  assert.equal(seeded.name, '我的课程资料库')
  assert.equal(seeded.sharing, 'private')
  assert.strictEqual(seeded.modelConfig, form.modelConfig)
  assert.equal(form.name, '')
})

test('switching scenarios updates template defaults but preserves manually edited fields', () => {
  const [course, research] = campusScenarios('zh-CN')
  const seeded = applyCampusScenario({ name: '', description: '' }, course!)
  assert.equal(applyCampusScenario(seeded, research!, course!).name, research!.name)
  const edited = applyCampusScenario({ ...seeded, name: '线性代数 2026 秋', description: '自定义用途' }, research!, course!)
  assert.equal(edited.name, '线性代数 2026 秋')
  assert.equal(edited.description, '自定义用途')
})

test('all supported languages retain stable scenario identity and nonempty metadata', () => {
  for (const locale of ['zh-CN', 'zh-TW', 'en-US', 'fr-FR']) {
    const scenarios = campusScenarios(locale)
    assert.deepEqual(scenarios.map(s => s.id), ['course', 'research', 'campus'])
    assert.ok(scenarios.every(s => s.name && s.description && s.examples))
  }
})
