import { atom, read, update } from 'claude-code'
import type { ModelEffort, Register } from 'claude-code'

const NEXT_EFFORT: Readonly<Record<ModelEffort, ModelEffort>> = {
  low: 'medium',
  medium: 'high',
  high: 'xhigh',
  xhigh: 'max',
  max: 'low',
}

// keybindings.json binds the ctrl+x e chord to this action. A mod Button gets a chord, never a single modified key.
const CYCLE_KEY_ACTION = 'app:cycleDiffBase'

const level = atom({ plugin: 'effort-cycle', key: 'level' } as const, null)

export const register: Register = on => {
  on('ui.render', { component: 'AbovePrompt' }, async ($, e) => {
    const current = await read($, level)
    const { Button } = $.ui.resolve(e)

    return (
      <Button
        key="effort"
        plain
        action={CYCLE_KEY_ACTION}
        label={`effort ${current ?? 'session'}`}
        onPress={() => update($, level, nextEffort)}
      />
    )
  })

  on('turn.step', async function* ($, e, next) {
    const sessionEffort = e.effort
    if (e.agentId !== undefined || typeof sessionEffort !== 'string') {
      return yield* next(e)
    }

    const current = await read($, level)
    if (current === null) {
      await update($, level, () => sessionEffort)
      return yield* next(e)
    }

    return yield* next({ ...e, effort: current })
  })

  on('command.run', { command: 'effort' }, async ($, e, next) => {
    await update($, level, () => null)

    return next(e)
  })
}

function nextEffort(current: ModelEffort | null): ModelEffort {
  return current === null ? 'low' : NEXT_EFFORT[current]
}
