import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { PrototypeMember } from '../prototype-types'

interface MemberSelectProps {
  id?: string
  members: PrototypeMember[]
  value: string
  onValueChange: (value: string) => void
  placeholder?: string
}

export const MemberSelect = ({
  id,
  members,
  value,
  onValueChange,
  placeholder = '从组织成员中选择',
}: MemberSelectProps) => (
  <Select value={value} onValueChange={onValueChange}>
    <SelectTrigger id={id}>
      <SelectValue placeholder={placeholder} />
    </SelectTrigger>
    <SelectContent>
      {members.map((member) => (
        <SelectItem key={member.id} value={member.id}>
          {member.name} · {member.role}
        </SelectItem>
      ))}
    </SelectContent>
  </Select>
)
