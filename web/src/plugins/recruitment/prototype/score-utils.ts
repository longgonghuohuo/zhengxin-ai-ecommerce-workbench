import type { PrototypeCriterion, PrototypeScore } from './prototype-types'

export const scoresComplete = (
  criteria: PrototypeCriterion[],
  scores: Record<string, PrototypeScore>
) => scoreProgress(criteria, scores).complete

export const scoreProgress = (
  criteria: PrototypeCriterion[],
  scores: Record<string, PrototypeScore>
) => {
  const scored = criteria.filter((criterion) => (scores[criterion.id]?.score ?? 0) > 0).length
  const evaluated = criteria.filter((criterion) =>
    Boolean(scores[criterion.id]?.note.trim())
  ).length
  return {
    total: criteria.length,
    scored,
    evaluated,
    unscored: criteria.length - scored,
    unevaluated: criteria.length - evaluated,
    complete: criteria.length > 0 && scored === criteria.length && evaluated === criteria.length,
  }
}

export const weightedScore = (
  criteria: PrototypeCriterion[],
  scores: Record<string, PrototypeScore>
) => {
  const totalWeight = criteria.reduce((total, criterion) => total + criterion.weight, 0)
  if (totalWeight <= 0) return 0
  const total = criteria.reduce((sum, criterion) => {
    const score = scores[criterion.id]?.score ?? 0
    return sum + score * criterion.weight
  }, 0)
  return total / totalWeight
}

export const availableWeightedScore = (
  criteria: PrototypeCriterion[],
  scores: Record<string, PrototypeScore>
): number | null => {
  const scored = criteria.filter((criterion) => (scores[criterion.id]?.score ?? 0) > 0)
  if (scored.length === 0) return null
  const totalWeight = scored.reduce((total, criterion) => total + criterion.weight, 0)
  if (totalWeight > 0) {
    return (
      scored.reduce(
        (total, criterion) => total + scores[criterion.id]!.score * criterion.weight,
        0
      ) / totalWeight
    )
  }
  return scored.reduce((total, criterion) => total + scores[criterion.id]!.score, 0) / scored.length
}
