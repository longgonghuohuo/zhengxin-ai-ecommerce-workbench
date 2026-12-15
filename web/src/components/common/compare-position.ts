export const clampPosition = (value: number): number =>
  Number.isFinite(value) ? Math.min(100, Math.max(0, value)) : 50

export const positionFromPointer = (clientX: number, rect: { left: number; width: number }) =>
  rect.width > 0 ? clampPosition(((clientX - rect.left) / rect.width) * 100) : 50
