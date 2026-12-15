import { useQuery } from '@tanstack/react-query'
import { useAuthStore } from '@/store/auth.store'
import { getTrainingCourse, getTrainingCourseList } from '../api'

export const TRAINING_CENTER_QUERY_KEY = 'training-center'

const useTrainingScope = () => {
  const userID = useAuthStore((state) => state.user?.ID ?? null)
  const orgID = useAuthStore((state) => state.user?.org_id ?? null)
  const authorityID = useAuthStore((state) => state.user?.authorityId ?? null)
  return { userID, orgID, authorityID }
}

export const useTrainingCourses = () => {
  const scope = useTrainingScope()
  return useQuery({
    queryKey: [TRAINING_CENTER_QUERY_KEY, scope, 'courses'],
    queryFn: getTrainingCourseList,
    staleTime: 5 * 60 * 1000,
  })
}

export const useTrainingCourse = (id?: string) => {
  const scope = useTrainingScope()
  return useQuery({
    queryKey: [TRAINING_CENTER_QUERY_KEY, scope, 'course', id],
    queryFn: () => getTrainingCourse(id as string),
    enabled: Boolean(id),
    staleTime: 0,
    gcTime: 0,
    refetchOnWindowFocus: true,
    refetchOnReconnect: true,
  })
}
