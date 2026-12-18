-- Copyright 2026 Jason Hall
-- SPDX-License-Identifier: Apache-2.0

-- Board icons may be an uploaded image (docs/DESIGN.md section 3.1): the id
-- of one of the board's own image attachments, or '' for none. The emoji in
-- boards.icon and this image are never both set.

-- +goose Up
ALTER TABLE boards ADD COLUMN icon_image TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE boards DROP COLUMN icon_image;
