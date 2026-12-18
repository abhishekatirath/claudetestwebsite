-- Day 8: exam catalogue. Generic for any exam, level, subject and syllabus.
-- +goose Up
CREATE TABLE exams (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code              text NOT NULL UNIQUE CHECK (code ~ '^[A-Z0-9_]{2,40}$'),
  slug              text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9-]{2,60}$'),
  name              text NOT NULL,
  short_name        text NOT NULL,
  conducting_body   text,
  description       text NOT NULL DEFAULT '',
  default_language  text NOT NULL DEFAULT 'en',
  is_active         boolean NOT NULL DEFAULT false,
  sort_order        int NOT NULL DEFAULT 0,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now()
);
CREATE TRIGGER exams_updated_at BEFORE UPDATE ON exams FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE education_levels (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code        text NOT NULL UNIQUE CHECK (code ~ '^[a-z0-9_]{2,40}$'),
  name        text NOT NULL,
  sort_order  int NOT NULL DEFAULT 0
);

CREATE TABLE exam_levels (
  exam_id             uuid NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
  education_level_id  uuid NOT NULL REFERENCES education_levels(id),
  PRIMARY KEY (exam_id, education_level_id)
);

CREATE TABLE tracks (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  exam_id      uuid NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
  slug         text NOT NULL CHECK (slug ~ '^[a-z0-9-]{2,60}$'),
  name         text NOT NULL,
  description  text NOT NULL DEFAULT '',
  target_year  int CHECK (target_year BETWEEN 2000 AND 2100),
  is_active    boolean NOT NULL DEFAULT true,
  sort_order   int NOT NULL DEFAULT 0,
  UNIQUE (exam_id, slug)
);

CREATE TABLE syllabi (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  exam_id        uuid NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
  version_label  text NOT NULL,
  source_url     text,
  verified_at    timestamptz,
  verified_by    uuid REFERENCES users(id),
  is_current     boolean NOT NULL DEFAULT false,
  notes          text NOT NULL DEFAULT '',
  created_at     timestamptz NOT NULL DEFAULT now(),
  UNIQUE (exam_id, version_label)
);
-- At most one current syllabus per exam.
CREATE UNIQUE INDEX syllabi_one_current ON syllabi (exam_id) WHERE is_current;

CREATE TABLE subjects (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  slug         text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9-]{2,60}$'),
  name         text NOT NULL,
  description  text NOT NULL DEFAULT '',
  created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE syllabus_subjects (
  syllabus_id  uuid NOT NULL REFERENCES syllabi(id) ON DELETE CASCADE,
  subject_id   uuid NOT NULL REFERENCES subjects(id),
  weight_hint  text,
  sort_order   int NOT NULL DEFAULT 0,
  PRIMARY KEY (syllabus_id, subject_id)
);

CREATE TABLE chapters (
  id                        uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  subject_id                uuid NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
  slug                      text NOT NULL CHECK (slug ~ '^[a-z0-9-]{2,80}$'),
  name                      text NOT NULL,
  description               text NOT NULL DEFAULT '',
  sort_order                int NOT NULL DEFAULT 0,
  unlock_mastery_threshold  numeric(4,3) NOT NULL DEFAULT 0.600 CHECK (unlock_mastery_threshold BETWEEN 0 AND 1),
  UNIQUE (subject_id, slug)
);

CREATE TABLE topics (
  id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  chapter_id           uuid NOT NULL REFERENCES chapters(id) ON DELETE CASCADE,
  slug                 text NOT NULL CHECK (slug ~ '^[a-z0-9-]{2,80}$'),
  name                 text NOT NULL,
  learning_objectives  text[] NOT NULL DEFAULT '{}',
  expected_time_sec    int NOT NULL DEFAULT 120 CHECK (expected_time_sec > 0),
  sort_order           int NOT NULL DEFAULT 0,
  UNIQUE (chapter_id, slug)
);

-- A student's chosen preparation (set during onboarding).
CREATE TABLE student_profiles (
  user_id             uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  exam_id             uuid REFERENCES exams(id),
  education_level_id  uuid REFERENCES education_levels(id),
  track_id            uuid REFERENCES tracks(id),
  target_exam_date    date,
  daily_minutes       int CHECK (daily_minutes BETWEEN 5 AND 600),
  time_zone           text NOT NULL DEFAULT 'Asia/Kolkata',
  language            text NOT NULL DEFAULT 'en',
  leaderboard_opt_in  boolean NOT NULL DEFAULT true,
  onboarding_step     text NOT NULL DEFAULT 'exam',
  updated_at          timestamptz NOT NULL DEFAULT now()
);
CREATE TRIGGER student_profiles_updated_at BEFORE UPDATE ON student_profiles FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TABLE student_profiles;
DROP TABLE topics;
DROP TABLE chapters;
DROP TABLE syllabus_subjects;
DROP TABLE subjects;
DROP TABLE syllabi;
DROP TABLE tracks;
DROP TABLE exam_levels;
DROP TABLE education_levels;
DROP TABLE exams;
