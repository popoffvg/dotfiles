import { expect, test } from 'claude-code/testing'
import type { Engine } from 'claude-code/testing'
import type { ModelEffort, On, TurnStepInput } from 'claude-code'

const BAND = {
  plugin: 'effort-cycle',
  surface: 'terminal',
  component: 'AbovePrompt',
  props: {
    hasSurvey: false,
    isCollapsed: false,
    isWorking: false,
    maxRows: 3,
    bodyColumns: 80,
    scroll: { offset: 0, bodyRows: 3 },
    view: {},
  },
} as const

test('a press after max starts again at low', async ($, on) => {
  recordSentEffort(on)
  await sendStep($, { effort: 'max' })
  const band = await $.ui.mount(BAND)

  await band.press({ key: 'effort' })

  expect((await band.find({ type: 'Button' }))?.props.label).toBe('effort low')
  await band.unmount()
})

test('the chosen effort goes out on the next main request', async ($, on) => {
  const sent = recordSentEffort(on)
  await sendStep($, { effort: 'medium' })
  const band = await $.ui.mount(BAND)
  await band.press({ key: 'effort' })
  await band.unmount()

  await sendStep($, { effort: 'medium' })

  expect(sent).toEqual(['medium', 'high'])
})

test('a subagent request keeps its own effort', async ($, on) => {
  const sent = recordSentEffort(on)
  await sendStep($, { effort: 'medium' })
  const band = await $.ui.mount(BAND)
  await band.press({ key: 'effort' })
  await band.unmount()

  await sendStep($, { effort: 'low', agentId: 'agent-1' })

  expect(sent).toEqual(['medium', 'low'])
})

test('/effort gives the effort back to the session', async ($, on) => {
  recordSentEffort(on)
  on('command.run', { command: 'effort' }, () => ({ text: '' }))
  await sendStep($, { effort: 'medium' })

  await $.command.run({
    command: 'effort',
    args: 'low',
    origin: { kind: 'composer' },
    presentation: { isFullscreen: false, columns: 80 },
  })

  const band = await $.ui.mount(BAND)
  expect((await band.find({ type: 'Button' }))?.props.label).toBe('effort session')
  await band.unmount()
})

function recordSentEffort(on: On): (ModelEffort | number | undefined)[] {
  const sent: (ModelEffort | number | undefined)[] = []
  on('turn.step', async function* (_, e) {
    sent.push(e.effort)

    return { turnId: e.turnId, index: e.index, answer: '', toolUses: [], stopReason: 'end_turn', usage: null }
  })

  return sent
}

async function sendStep($: Engine, fields: Pick<TurnStepInput, 'effort' | 'agentId'>): Promise<void> {
  const stream = $.turn.step({ turnId: 'turn-1', index: 0, model: 'opus', messageCount: 1, ...fields })
  for await (const _ of stream) {
  }
  await stream.result
}
