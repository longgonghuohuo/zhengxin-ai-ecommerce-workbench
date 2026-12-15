export interface CourseTranscriptSection {
  id: string
  timestamp?: string
  speaker?: string
  content: string
}

export interface TrainingCourseSummary {
  id: string
  title: string
  date: string
  replayUrl: string
}

export interface TrainingCourse extends TrainingCourseSummary {
  replayPassword: string
  transcript: CourseTranscriptSection[]
}
