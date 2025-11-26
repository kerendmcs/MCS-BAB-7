-- +migrate Up
-- +migrate StatementBegin

CREATE TABLE servo(
 id INT PRIMARY KEY,
 srv_status INT
);

-- +migrate StatementEnd