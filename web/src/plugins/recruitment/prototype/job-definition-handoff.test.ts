import { describe, expect, it } from 'vitest'
import { createEmptyJobDefinitionDraft } from '../job-definition/job-definition-contract'
import { createJobCardFixture } from '../job-definition/job-card-test-fixture'
import { standaloneStorageKeys } from '../job-definition/standalone-job-definition-runtime'
import { initialPrototypeJobs, prototypeMembers } from './prototype-data'
import {
  createRecruitmentWorkspaceInitialState,
  mergeJobCardIntoPrototypeJobs,
  readGeneratedJobCard,
} from './job-definition-handoff'

const makeCard = () => {
  const draft = createEmptyJobDefinitionDraft()
  return createJobCardFixture({
    modelId: 7,
    title: 'FDE 工程师',
    department: '解决方案部',
    jdText: '负责企业 AI 项目的需求澄清、方案设计和结果交付。',
    clarification: {
      hiringReason: '缺少能够独立交付的人',
      ninetyDayOutcome: '完成一个项目上线和回读',
      keyScenario: '客户需求模糊且时间紧迫',
      mustHave: '复杂 B 端项目交付',
      trainableAndBonus: 'AI 工具实践',
      disqualifiers: '无法说清个人贡献',
    },
    owners: {
      hr: { id: 'member-hr', name: '传忻 · HRBP' },
      business: { id: 'member-fde', name: '林然 · FDE 负责人' },
      final: { id: 'member-business', name: '周嘉 · 业务负责人' },
    },
    prompt: { version: 4, content: '根据 JD 和澄清生成可核验的岗位卡' },
  })
}

describe('job definition handoff', () => {
  it('把已生成岗位卡合并到同一岗位，保留漏斗并替换评分标准', () => {
    const card = makeCard()
    const result = mergeJobCardIntoPrototypeJobs(initialPrototypeJobs, prototypeMembers, card)
    const fde = result.jobs.find((job) => job.id === result.jobId)

    expect(result.jobId).toBe('job-fde')
    expect(fde?.funnel).toEqual(initialPrototypeJobs[0]?.funnel)
    expect(fde?.criteriaVersion).toBe(4)
    expect(fde?.criteria).toHaveLength(6)
    expect(fde?.criteria[0]?.label).toBe('结果交付')
    expect(fde?.stageOwners).toMatchObject({
      hr: 'member-chuanxin',
      business: 'member-linran',
      final: 'member-zhoujia',
      hired: 'member-xuting',
    })
  })

  it('读不到合法岗位卡时只回退，不改写现有岗位', () => {
    const storage = new Map<string, string>()
    const storageAdapter = {
      getItem: (key: string) => storage.get(key) ?? null,
    }
    storage.set(standaloneStorageKeys.draft, '{broken json')

    expect(readGeneratedJobCard(storageAdapter)).toBeNull()
    expect(
      createRecruitmentWorkspaceInitialState({
        jobs: initialPrototypeJobs,
        members: prototypeMembers,
        storage: storageAdapter,
        search: '?from=job-card',
      })
    ).toEqual({ jobs: initialPrototypeJobs, view: { name: 'jobs' }, handedOffJobId: null })
  })

  it('从岗位卡进入时直达该岗位候选人看板', () => {
    const card = makeCard()
    const storage = new Map<string, string>()
    storage.set(
      standaloneStorageKeys.draft,
      JSON.stringify({
        ...createEmptyJobDefinitionDraft(),
        step: 'card',
        card,
      })
    )

    const result = createRecruitmentWorkspaceInitialState({
      jobs: initialPrototypeJobs,
      members: prototypeMembers,
      storage: { getItem: (key: string) => storage.get(key) ?? null },
      search: '?from=job-card',
    })

    expect(result.view).toEqual({ name: 'pipeline', jobId: 'job-fde' })
    expect(result.handedOffJobId).toBe('job-fde')
  })
})
