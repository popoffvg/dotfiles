export type CycledEffort = 'low' | 'medium' | 'high' | 'xhigh' | 'max'

declare module 'claude-code' {
  interface PluginState {
    'effort-cycle': {
      level: CycledEffort | null
    }
  }
}
