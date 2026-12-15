import { describe, expect, it } from 'vitest'
import {
  normalizeCustomerList,
  parseCustomerIntelligenceError,
  projectServiceCustomerDashboard,
} from './normalizers'

describe('customer-intelligence API normalizers', () => {
  it('normalizes null customer items to an empty array without inventing totals', () => {
    const result = normalizeCustomerList(
      {
        items: null,
        total: 0,
        page: 1,
        page_size: 20,
        data_as_of: '2026-08-10T18:30:00+08:00',
        source_status: 'stale',
        data_mode: 'remote',
      },
      { page: 1, pageSize: 20 }
    )

    expect(result.items).toEqual([])
    expect(result.total).toBe(0)
    expect(result.source_status).toBe('stale')
  })

  it('preserves structured permission errors instead of flattening them to empty data', () => {
    const result = parseCustomerIntelligenceError({
      code: 7,
      msg: '无权查看',
      data: {
        kind: 'permission_denied',
        message: '无权查看',
        request_id: 'req-1',
        retryable: false,
      },
    })

    expect(result).toEqual({
      kind: 'permission_denied',
      message: '无权查看',
      request_id: 'req-1',
      retryable: false,
    })
  })

  it('projects roster customers and sends unclassified customers to the unassigned pool', () => {
    const projection = projectServiceCustomerDashboard([
      {
        customer_uid: 'cust-active',
        display_name: '合成在服客户',
        aliases: [],
        manager: { status: 'confirmed', manager_name: '合成经理' },
        state_summary: '',
        data_as_of: '2026-08-12T00:00:00Z',
        source_status: 'healthy',
        data_mode: 'remote',
        service_period: {
          status: 'active',
          ends_at: '2026-12-31T00:00:00Z',
          source_status: 'confirmed',
        },
        last_customer_message_at: '2026-08-11T00:00:00Z',
        last_meeting_at: '2026-08-10T00:00:00Z',
        achievements: [{ text: '完成里程碑', evidence_event_ids: ['evt-1'] }],
        landed_skills: [{ text: '销售助手', evidence_event_ids: ['evt-1'] }],
        current_step: { text: '试运行', evidence_event_ids: ['evt-1'] },
        next_step: { text: '收集反馈', evidence_event_ids: ['evt-1'] },
        needs_follow_up: true,
        dashboard_projection_status: 'confirmed',
      },
      {
        customer_uid: 'cust-unknown',
        display_name: '合成待确认客户',
        aliases: [],
        manager: { status: 'pending' },
        state_summary: '',
        data_as_of: '2026-08-12T00:00:00Z',
        source_status: 'stale',
        data_mode: 'remote',
        service_period: { status: 'unknown', source_status: 'pending' },
        achievements: [],
        landed_skills: [],
        dashboard_projection_status: 'pending',
      },
    ])

    expect(projection.records).toHaveLength(2)
    expect(projection.records[0]).toMatchObject({
      customer_uid: 'cust-active',
      manager_name: '合成经理',
      service_status: 'active',
      achievements: ['完成里程碑'],
      current_step: '试运行',
    })
    expect(projection.unclassifiedCount).toBe(1)
    expect(projection.records[1]).toMatchObject({
      customer_uid: 'cust-unknown',
      roster_status: 'unassigned',
      service_status: null,
    })
    expect(projection.hasDashboardContract).toBe(true)
  })
})
