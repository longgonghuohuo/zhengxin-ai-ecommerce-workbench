import { Badge } from '@/components/ui/badge'
import type { ManagerStatus, SourceStatus, SourceType } from '../types'
import { managerStatusLabel, sourceStatusLabel, sourceTypeLabel } from './status'

export const ManagerStatusBadge = ({ status }: { status: ManagerStatus }) => (
  <Badge
    variant={status === 'confirmed' ? 'secondary' : 'outline'}
    className={status === 'pending' ? 'border-dashed' : undefined}
  >
    {managerStatusLabel(status)}
  </Badge>
)

export const SourceStatusBadge = ({ status }: { status: SourceStatus }) => (
  <Badge variant={status === 'error' ? 'destructive' : 'outline'}>
    {sourceStatusLabel(status)}
  </Badge>
)

export const SourceTypeBadge = ({ sourceType }: { sourceType: SourceType }) => (
  <Badge variant="outline">{sourceTypeLabel(sourceType)}</Badge>
)
