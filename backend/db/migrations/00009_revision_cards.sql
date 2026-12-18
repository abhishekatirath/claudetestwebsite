-- Days 42-45: Mistake Library follow-ups, revision cards (formulas, graphs,
-- concepts) with spaced repetition, and settings history for game rules.
-- +goose Up
CREATE TABLE revision_cards (
  id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  topic_id            uuid NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
  kind                text NOT NULL CHECK (kind IN ('formula', 'graph', 'concept', 'definition')),
  title               text NOT NULL CHECK (length(title) BETWEEN 1 AND 200),
  front_md            text NOT NULL,
  back_md             text NOT NULL,
  -- Optional graph drawn by the app: {"xLabel","yLabel","logX","series":[{"name","points":[[x,y],...]}]}
  graph               jsonb,
  author_id           uuid REFERENCES users(id),
  source_id           uuid REFERENCES sources(id),
  review_status       review_status NOT NULL DEFAULT 'draft',
  version             int NOT NULL DEFAULT 1,
  published_at        timestamptz,
  created_at          timestamptz NOT NULL DEFAULT now(),
  updated_at          timestamptz NOT NULL DEFAULT now(),
  CHECK (kind <> 'graph' OR graph IS NOT NULL)
);
CREATE TRIGGER revision_cards_updated_at BEFORE UPDATE ON revision_cards FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE INDEX revision_cards_topic_idx ON revision_cards (topic_id) WHERE review_status = 'published';

-- One row per student and card: a simple SM-2 style schedule.
CREATE TABLE user_card_states (
  user_id           uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  card_id           uuid NOT NULL REFERENCES revision_cards(id) ON DELETE CASCADE,
  ease              numeric(4,2) NOT NULL DEFAULT 2.50 CHECK (ease BETWEEN 1.30 AND 3.00),
  interval_days     int NOT NULL DEFAULT 0 CHECK (interval_days >= 0),
  reps              int NOT NULL DEFAULT 0,
  lapses            int NOT NULL DEFAULT 0,
  due_on            date NOT NULL,
  last_reviewed_at  timestamptz,
  PRIMARY KEY (user_id, card_id)
);
CREATE INDEX user_card_states_due_idx ON user_card_states (user_id, due_on);

ALTER TABLE content_reviews DROP CONSTRAINT content_reviews_entity_type_check;
ALTER TABLE content_reviews ADD CONSTRAINT content_reviews_entity_type_check
  CHECK (entity_type IN ('question', 'lesson', 'card', 'interview'));

INSERT INTO xp_rules (code, description, base_xp, multipliers, daily_cap, cooldown_hours) VALUES
  ('card_review', 'Revision card reviewed', 2, '{}', 40, NULL);

-- +goose Down
ALTER TABLE xp_transactions DISABLE TRIGGER xp_transactions_no_update;
DELETE FROM xp_transactions WHERE rule_code = 'card_review';
ALTER TABLE xp_transactions ENABLE TRIGGER xp_transactions_no_update;
DELETE FROM xp_rules WHERE code = 'card_review';
DELETE FROM content_reviews WHERE entity_type IN ('card', 'interview');
ALTER TABLE content_reviews DROP CONSTRAINT content_reviews_entity_type_check;
ALTER TABLE content_reviews ADD CONSTRAINT content_reviews_entity_type_check
  CHECK (entity_type IN ('question', 'lesson'));
DROP TABLE user_card_states;
DROP TABLE revision_cards;
