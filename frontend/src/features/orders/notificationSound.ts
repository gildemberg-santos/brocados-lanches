/**
 * Som curto de notificação gerado com Web Audio, sem arquivo de áudio ou rede.
 * O contexto é criado por evento e fechado quando o último tom termina.
 * Se o navegador bloquear o áudio até uma interação, a tentativa é silenciosa
 * e o restante da notificação continua funcionando.
 */

const TONES_HZ = [880, 1174.66] as const
const TONE_SECONDS = 0.12
const GAP_SECONDS = 0.04
const PEAK_VOLUME = 0.08

/** Volume do painel administrativo: mais alto que o acompanhamento público. */
export const ADMIN_PEAK_VOLUME = 0.5

let sharedContext: AudioContext | null = null

function getAudioContext(): AudioContext | null {
  const AudioContextConstructor = window.AudioContext
  if (typeof AudioContextConstructor !== 'function') return null
  if (sharedContext && sharedContext.state !== 'closed') return sharedContext
  try {
    sharedContext = new AudioContextConstructor()
    return sharedContext
  } catch {
    return null
  }
}

/**
 * Desbloqueia o áudio durante um gesto do usuário (clique/toque/tecla).
 * Navegadores móveis e desktop podem bloquear áudio até essa interação.
 */
export async function unlockNotificationSound(): Promise<boolean> {
  const context = getAudioContext()
  if (!context) return false
  try {
    if (context.state === 'suspended') {
      await context.resume()
    }
    // Toca um buffer silencioso para satisfazer a política de autoplay.
    const buffer = context.createBuffer(1, 1, context.sampleRate)
    const source = context.createBufferSource()
    source.buffer = buffer
    source.connect(context.destination)
    source.start(0)
    return context.state === 'running'
  } catch {
    return false
  }
}

export function playNotificationSound(peakVolume: number = PEAK_VOLUME): boolean {
  const context = getAudioContext()
  if (!context) return false

  const volume = Math.min(Math.max(peakVolume, 0), 1)

  try {
    if (context.state === 'suspended') {
      void context.resume().catch(() => undefined)
    }

    const firstToneAt = context.currentTime + 0.01
    const nodes: Array<OscillatorNode | GainNode> = []

    TONES_HZ.forEach((frequency, index) => {
      const startAt = firstToneAt + index * (TONE_SECONDS + GAP_SECONDS)
      const oscillator = context.createOscillator()
      const gain = context.createGain()

      oscillator.type = 'sine'
      oscillator.frequency.setValueAtTime(frequency, startAt)
      gain.gain.setValueAtTime(0, startAt)
      gain.gain.linearRampToValueAtTime(volume, startAt + 0.01)
      gain.gain.linearRampToValueAtTime(0, startAt + TONE_SECONDS)

      oscillator.connect(gain)
      gain.connect(context.destination)
      oscillator.start(startAt)
      oscillator.stop(startAt + TONE_SECONDS)
      nodes.push(oscillator, gain)

      if (index === TONES_HZ.length - 1) {
        oscillator.onended = () => {
          for (const node of nodes) node.disconnect()
        }
      }
    })

    return true
  } catch {
    return false
  }
}

let unlockInstalled = false

/** Registra desbloqueio de áudio no primeiro gesto do usuário. */
export function installNotificationSoundUnlock(): void {
  if (unlockInstalled || typeof window === 'undefined') return
  unlockInstalled = true
  const handler = (): void => {
    void unlockNotificationSound().finally(() => {
      window.removeEventListener('pointerdown', handler)
      window.removeEventListener('keydown', handler)
      window.removeEventListener('touchstart', handler)
    })
  }
  window.addEventListener('pointerdown', handler, { passive: true })
  window.addEventListener('keydown', handler)
  window.addEventListener('touchstart', handler, { passive: true })
}
