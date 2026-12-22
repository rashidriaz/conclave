ALTER TABLE projects
    ADD COLUMN repo_path   text NOT NULL DEFAULT '',
    ADD COLUMN isolated    boolean NOT NULL DEFAULT true,
    ADD COLUMN base_branch text NOT NULL DEFAULT 'main';
