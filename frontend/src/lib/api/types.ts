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

// ---- Days 22-41: lessons, practice, tests and game progress ----

export type QuestionType = 'mcq_single' | 'mcq_multi' | 'numeric'

export type StudentOption = { id: string; label: string; bodyMd: string }

/** A question as a student sees it before answering (no answer key). */
export type StudentQuestion = {
  id: string
  type: QuestionType
  stemMd: string
  options: StudentOption[]
  units: string | null
  marksHint: number | null
  difficulty: number
  topicIds: string[]
  isOfficialPyq: boolean
  version: number
}

export type AnswerInput = { optionIds?: string[]; value?: number }

export type Badge = { code: string; name: string; description: string; awardedAt: string }

/** What an action earned (XP, level, badges, missions, mastery). */
export type Outcome = {
  xpAwarded: number
  totalXp: number
  level: number
  levelUp: boolean
  newBadges: Badge[]
  missionsCompleted: string[]
  streak: number
  mastery?: number
  topicMastered?: boolean
}

export type Reveal = {
  correctOptionIds?: string[]
  numericMin?: number
  numericMax?: number
  units?: string | null
  explanationMd: string
}

export type NextQuestion = { question: StudentQuestion | null; reason: 'adaptive' | 'review' | 'none'; studentRating: number }

export type AnswerResult = Reveal & { isCorrect: boolean; progress: Outcome }

export type Lesson = {
  id: string
  topicId: string
  slug: string
  title: string
  bodyMd: string
  learningLevel: string
  difficulty: number
  learningObjective: string
  estMinutes: number
  minReadSeconds: number
  sortOrder: number
  version: number
  publishedAt: string | null
}

export type LessonState = {
  lesson: Lesson
  startedAt: string
  completedAt: string | null
  canCompleteAt: string
  minReadSeconds: number
  progress?: Outcome
}

export type AttemptQuestion = {
  number: number
  question: StudentQuestion
  marks: number
  answer: AnswerInput | null
  markedForReview: boolean
}

export type AttemptStatus = 'in_progress' | 'submitted' | 'expired'

export type Attempt = {
  id: string
  kind: 'topic' | 'boss'
  title: string
  status: AttemptStatus
  startedAt: string
  deadlineAt: string | null
  submittedAt: string | null
  serverNow: string
  topicId: string | null
  chapterId: string | null
  passFraction: number | null
  questions: AttemptQuestion[]
}

export type ResultQuestion = AttemptQuestion & Reveal & { isCorrect: boolean | null; marksAwarded: number }

export type TestResult = {
  attemptId: string
  title: string
  kind: 'topic' | 'boss'
  status: AttemptStatus
  score: number
  maxScore: number
  correct: number
  wrong: number
  unanswered: number
  timeTakenSec: number
  passed: boolean | null
  chapterId: string | null
  topicId: string | null
  questions: ResultQuestion[]
  progress?: Outcome
  submittedAt: string | null
}

export type Mission = { code: string; title: string; target: number; progress: number; xpReward: number; completed: boolean }

export type BadgeView = {
  code: string
  name: string
  description: string
  earned: boolean
  awardedAt: string | null
  criteria: Record<string, number>
}

export type XPEntry = { rule: string; amount: number; sourceType: string; createdAt: string }

export type TopicStat = {
  topicId: string
  name: string
  attempts: number
  correct: number
  accuracy: number
  mastery: number
  avgTimeRatio: number
  rating: number
  lastPractisedAt: string | null
  masteredAt: string | null
  revisionDue: string | null
}

export type Stats = {
  topics: TopicStat[]
  attempts: number
  correct: number
  revisionDue: { topicId: string; name: string; dueOn: string; mastery: number }[]
}

export type BossDefeat = { chapterId: string; defeatedAt: string }

// ---- Days 42-87 ----

export type MistakeCategory =
  | 'conceptual' | 'calculation' | 'formula' | 'misreading' | 'time_management' | 'guessing' | 'forgotten' | 'uncategorised'

export type Mistake = {
  id: string
  questionId: string
  topicId: string | null
  topicName: string
  category: MistakeCategory
  status: 'open' | 'reviewing' | 'defeated'
  followupsRequired: number
  followupsCorrect: number
  preview: string
  createdAt: string
  defeatedAt: string | null
}

export type MistakeDetail = Mistake & {
  question: StudentQuestion
  yourAnswer: AnswerInput | null
  explanationMd: string
  correctOptionIds?: string[]
  numericMin?: number
  numericMax?: number
}

export type MistakeProgress = { id: string; status: Mistake['status']; followupsCorrect: number; followupsRequired: number }

export type Graph = { xLabel: string; yLabel: string; logX: boolean; series: { name: string; points: [number, number][] }[] }

export type RevisionCard = {
  id: string
  topicId: string
  topicName?: string
  kind: 'formula' | 'graph' | 'concept' | 'definition'
  title: string
  frontMd: string
  backMd: string
  graph: Graph | null
  new?: boolean
  reviewStatus?: string
  version: number
}

export type Grade = 'again' | 'hard' | 'good' | 'easy'

export type Recommendation = {
  kind: 'mistakes' | 'revise' | 'weak' | 'lesson' | 'start'
  topicId: string
  topicName: string
  chapterName: string
  reason: string
  mastery: number
}

export type InterviewQuestion = {
  id: string
  topicId: string | null
  topicName?: string
  role: string
  difficulty: number
  questionMd: string
  tries: number
  bestConfidence: number
}

export type LeaderboardEntry = { rank: number; displayName: string; value: number; me: boolean }
export type Leaderboard = { kind: string; weekStart: string; items: LeaderboardEntry[]; me: LeaderboardEntry | null; minAnswers: number }

export type TutorHit = { kind: 'lesson' | 'card'; id: string; title: string; topicId: string; topicName: string; excerpt: string }
