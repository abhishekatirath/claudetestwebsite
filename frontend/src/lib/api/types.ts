/** Shapes returned by the API (see api/openapi.yaml). */

export type Role = 'student' | 'author' | 'reviewer' | 'admin'

export type User = {
  id: string
  email: string
  displayName: string
  roles: Role[]
  emailVerified: boolean
  createdAt: string
}

export type Session = {
  accessToken: string
  accessTokenExpiresAt: string
  user: User
}

export type OnboardingStep = 'exam' | 'level' | 'done'

export type Profile = {
  examId: string | null
  educationLevelId: string | null
  trackId: string | null
  targetExamDate: string | null
  dailyMinutes: number | null
  leaderboardOptIn: boolean
  onboardingStep: OnboardingStep
}

export type Progress = {
  totalXp: number
  level: number
  levelTitle: string
  levelXp: number
  nextLevelXp: number
  currentStreak: number
  longestStreak: number
  topicsMastered: number
}

export type Exam = {
  id: string
  code: string
  slug: string
  name: string
  shortName: string
  conductingBody: string | null
  description: string
  isActive: boolean
}

export type Level = { id: string; code: string; name: string }

export type Track = { id: string; slug: string; name: string; description: string; targetYear: number | null }

export type Syllabus = {
  version: string
  verified: boolean
  verifiedAt: string | null
  sourceUrl: string | null
  notes: string
}

export type ExamDetail = Exam & { levels: Level[]; tracks: Track[]; syllabus: Syllabus | null }

export type SubjectSummary = {
  id: string
  slug: string
  name: string
  description: string
  weightHint: string | null
  chapterCount: number
  topicCount: number
}

export type TopicNode = { id: string; slug: string; name: string; mastery: number | null; attempts: number | null }

export type ChapterNode = {
  id: string
  slug: string
  name: string
  part: string
  unlockThreshold: number
  unlocked: boolean | null
  mastery: number | null
  topics: TopicNode[]
}

export type SubjectMap = { id: string; slug: string; name: string; description: string; chapters: ChapterNode[] }

export type LessonSummary = {
  id: string
  slug: string
  title: string
  learningLevel: string
  difficulty: number
  estMinutes: number
}

export type Ref = { id: string; slug: string; name: string }

export type TopicDetail = {
  id: string
  slug: string
  name: string
  learningObjectives: string[]
  expectedTimeSec: number
  chapter: Ref
  subject: Ref
  lessons: LessonSummary[]
  publishedQuestions: number
  mastery: number | null
  attempts: number | null
  unlocked: boolean | null
}

export type List<T> = { items: T[] }
