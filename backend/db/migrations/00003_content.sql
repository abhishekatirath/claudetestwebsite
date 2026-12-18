-- Day 8: lessons, questions and the review workflow.
-- +goose Up
CREATE TYPE review_status AS ENUM ('draft', 'in_review', 'changes_requested', 'approved', 'published', 'unpublished');

CREATE TABLE sources (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  kind               text NOT NULL CHECK (kind IN ('team', 'book', 'official_pyq', 'contributor', 'other')),
  name               text NOT NULL,
  citation           text NOT NULL DEFAULT '',
  permission_status  text NOT NULL DEFAULT 'not_required'
                     CHECK (permission_status IN ('not_required', 'pending', 'granted', 'refused')),
  licence_notes      text NOT NULL DEFAULT ''
);

CREATE TABLE question_types (
  code        text PRIMARY KEY,
  name        text NOT NULL,
  is_enabled  boolean NOT NULL DEFAULT false
);

CREATE TABLE passages (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  body_md     text NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE questions (
  id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  type_code           text NOT NULL REFERENCES question_types(code),
  stem_md             text NOT NULL,
  marks_hint          numeric(4,2),
  difficulty          smallint NOT NULL CHECK (difficulty BETWEEN 1 AND 5),
  learning_level      text NOT NULL DEFAULT 'btech' CHECK (learning_level IN ('diploma', 'btech', 'mtech', 'gate')),
  learning_objective  text NOT NULL DEFAULT '',
  units               text,
  language            text NOT NULL DEFAULT 'en',
  passage_id          uuid REFERENCES passages(id),
  source_id           uuid NOT NULL REFERENCES sources(id),
  exam_year           int CHECK (exam_year BETWEEN 1980 AND 2100),
  is_official_pyq     boolean NOT NULL DEFAULT false,
  copyright_status    text NOT NULL DEFAULT 'original'
                      CHECK (copyright_status IN ('original', 'cleared', 'pending', 'restricted')),
  author_id           uuid REFERENCES users(id),
  review_status       review_status NOT NULL DEFAULT 'draft',
  version             int NOT NULL DEFAULT 1,
  published_at        timestamptz,
  created_at          timestamptz NOT NULL DEFAULT now(),
  updated_at          timestamptz NOT NULL DEFAULT now(),
  -- Never label a question as an official previous-year question unless its
  -- year is known and rights are cleared.
  CONSTRAINT official_pyq_needs_year_and_rights
    CHECK (NOT is_official_pyq OR (exam_year IS NOT NULL AND copyright_status = 'cleared'))
);
CREATE TRIGGER questions_updated_at BEFORE UPDATE ON questions FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE INDEX questions_status_idx ON questions (review_status);

-- Options for MCQ / MSQ / assertion-reason / match. is_correct is never sent
-- to students before they answer.
CREATE TABLE question_options (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  question_id  uuid NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
  label        text NOT NULL,
  body_md      text NOT NULL,
  is_correct   boolean NOT NULL DEFAULT false,
  match_group  text,
  sort_order   int NOT NULL DEFAULT 0,
  UNIQUE (question_id, label)
);

CREATE TABLE question_numeric_answers (
  question_id     uuid PRIMARY KEY REFERENCES questions(id) ON DELETE CASCADE,
  min_value       numeric NOT NULL,
  max_value       numeric NOT NULL,
  units           text,
  decimal_places  smallint CHECK (decimal_places BETWEEN 0 AND 6),
  CHECK (min_value <= max_value)
);

CREATE TABLE question_explanations (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  question_id  uuid NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
  body_md      text NOT NULL,
  author_id    uuid REFERENCES users(id),
  version      int NOT NULL DEFAULT 1,
  created_at   timestamptz NOT NULL DEFAULT now(),
  UNIQUE (question_id, version)
);

-- Frozen copies of each published version, so past attempts always show what
-- the student actually saw.
CREATE TABLE question_versions (
  question_id  uuid NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
  version      int NOT NULL,
  snapshot     jsonb NOT NULL,
  created_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (question_id, version)
);

CREATE TABLE question_topics (
  question_id  uuid NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
  topic_id     uuid NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
  is_primary   boolean NOT NULL DEFAULT true,
  PRIMARY KEY (question_id, topic_id)
);
CREATE INDEX question_topics_topic_idx ON question_topics (topic_id);

CREATE TABLE tags (
  id    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  kind  text NOT NULL CHECK (kind IN ('exam', 'year', 'concept', 'skill', 'other')),
  name  text NOT NULL,
  UNIQUE (kind, name)
);

CREATE TABLE question_tags (
  question_id  uuid NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
  tag_id       uuid NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
  PRIMARY KEY (question_id, tag_id)
);

CREATE TABLE lessons (
  id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  topic_id            uuid NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
  slug                text NOT NULL CHECK (slug ~ '^[a-z0-9-]{2,80}$'),
  title               text NOT NULL,
  body_md             text NOT NULL DEFAULT '',
  learning_level      text NOT NULL DEFAULT 'btech' CHECK (learning_level IN ('diploma', 'btech', 'mtech', 'gate')),
  difficulty          smallint NOT NULL DEFAULT 2 CHECK (difficulty BETWEEN 1 AND 5),
  learning_objective  text NOT NULL DEFAULT '',
  est_minutes         int NOT NULL DEFAULT 10 CHECK (est_minutes BETWEEN 1 AND 240),
  min_read_seconds    int NOT NULL DEFAULT 60 CHECK (min_read_seconds >= 0),
  author_id           uuid REFERENCES users(id),
  source_id           uuid REFERENCES sources(id),
  review_status       review_status NOT NULL DEFAULT 'draft',
  version             int NOT NULL DEFAULT 1,
  sort_order          int NOT NULL DEFAULT 0,
  published_at        timestamptz,
  created_at          timestamptz NOT NULL DEFAULT now(),
  updated_at          timestamptz NOT NULL DEFAULT now(),
  UNIQUE (topic_id, slug)
);
CREATE TRIGGER lessons_updated_at BEFORE UPDATE ON lessons FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE media_assets (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  storage_key  text NOT NULL UNIQUE,
  alt_text     text NOT NULL,
  licence      text NOT NULL,
  owner        text NOT NULL,
  uploaded_by  uuid REFERENCES users(id),
  created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE content_reviews (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  entity_type  text NOT NULL CHECK (entity_type IN ('question', 'lesson')),
  entity_id    uuid NOT NULL,
  version      int NOT NULL,
  reviewer_id  uuid NOT NULL REFERENCES users(id),
  decision     text NOT NULL CHECK (decision IN ('approved', 'changes_requested')),
  comments     text NOT NULL DEFAULT '',
  decided_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX content_reviews_entity_idx ON content_reviews (entity_type, entity_id);

CREATE TABLE question_reports (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  question_id  uuid NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
  user_id      uuid REFERENCES users(id) ON DELETE SET NULL,
  reason       text NOT NULL CHECK (reason IN ('wrong_answer', 'typo', 'unclear', 'diagram', 'other')),
  details      text NOT NULL DEFAULT '' CHECK (length(details) <= 2000),
  status       text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'fixed', 'rejected')),
  resolved_by  uuid REFERENCES users(id),
  resolved_at  timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now()
);

INSERT INTO question_types (code, name, is_enabled) VALUES
  ('mcq_single', 'Single correct MCQ', true),
  ('mcq_multi', 'Multiple correct MCQ (MSQ)', true),
  ('numeric', 'Numerical answer (NAT)', true),
  ('assertion_reason', 'Assertion and reason', false),
  ('match', 'Match the following', false),
  ('passage', 'Passage or data based', false);

INSERT INTO sources (kind, name, citation) VALUES
  ('team', 'Engineering Quest team', 'Original practice content written for Engineering Quest.');

-- +goose Down
DROP TABLE question_reports;
DROP TABLE content_reviews;
DROP TABLE media_assets;
DROP TABLE lessons;
DROP TABLE question_tags;
DROP TABLE tags;
DROP TABLE question_topics;
DROP TABLE question_versions;
DROP TABLE question_explanations;
DROP TABLE question_numeric_answers;
DROP TABLE question_options;
DROP TABLE questions;
DROP TABLE passages;
DROP TABLE question_types;
DROP TABLE sources;
DROP TYPE review_status;
