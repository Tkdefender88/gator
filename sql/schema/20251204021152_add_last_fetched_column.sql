-- +goose Up
-- +goose StatementBegin
alter table feeds add column last_fetched timestamptz;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table feeds drop column last_fetched;
-- +goose StatementEnd
