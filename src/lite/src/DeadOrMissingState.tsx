import { MISSING_COPY, type MissingKind } from './missingState'

/** 不白屏、不伪造可玩：说明原因 + 原始出处 + 重试（重试可选）。 */
export function DeadOrMissingState({
  kind,
  url,
  onRetry,
}: {
  kind: MissingKind
  url?: string
  onRetry?: () => void
}) {
  return (
    <div className="workFrame fallback missingState" data-state={kind} role="status">
      <p>{MISSING_COPY[kind]}</p>
      <div className="missingActions">
        {url ? (
          <a href={url} target="_blank" rel="noopener noreferrer">
            打开原始出处 →
          </a>
        ) : null}
        {onRetry ? (
          <button type="button" className="tab" onClick={onRetry}>
            重试
          </button>
        ) : null}
      </div>
    </div>
  )
}
