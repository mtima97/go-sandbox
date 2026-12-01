CREATE TABLE "resume"
(
    id    integer
        constraint resume_pk
            primary key autoincrement,
    phone varchar(12), email varchar, salary numeric(6, 1), created_at text default current_timestamp not null,
    constraint check_phone
        check (length(phone) <= 12)
);

CREATE TABLE "lang"
(
    id        integer
        constraint lang_pk
            primary key autoincrement,
    code_name varchar,
    constraint check_lang
        check (code_name in ('ru', 'en'))
);

CREATE TABLE "skills" (
            resume_id INTEGER NOT NULL,
            name TEXT NOT NULL,
            sort_order INTEGER NOT NULL,
            UNIQUE (resume_id, sort_order),
            FOREIGN KEY (resume_id) REFERENCES resume(id) ON DELETE CASCADE
        );

CREATE TABLE education (
          id INTEGER PRIMARY KEY,
          resume_id INTEGER NOT NULL REFERENCES resume(id) ON DELETE CASCADE,
          university TEXT,
          start_dt TEXT,
          end_dt TEXT
      );

CREATE TABLE education_t9n (
          education_id INTEGER NOT NULL REFERENCES education(id) ON DELETE CASCADE,
          lang_id INTEGER NOT NULL REFERENCES lang(id),
          achiev TEXT NOT NULL,
          PRIMARY KEY (education_id, lang_id)
      );

CREATE TABLE experience (
          id INTEGER PRIMARY KEY,
          resume_id INTEGER NOT NULL REFERENCES resume(id) ON DELETE CASCADE,
          company TEXT,
          start_dt TEXT,
          end_dt TEXT
      );

CREATE TABLE experience_t9n (
          experience_id INTEGER NOT NULL REFERENCES experience(id) ON DELETE CASCADE,
          lang_id INTEGER NOT NULL REFERENCES lang(id),
          achiev TEXT NOT NULL,
          position TEXT,
          location TEXT,
          PRIMARY KEY (experience_id, lang_id)
      );

CREATE TABLE "proficiency" (
          id INTEGER PRIMARY KEY,
          resume_id INTEGER NOT NULL REFERENCES resume(id) ON DELETE CASCADE,
          level INTEGER NOT NULL DEFAULT 0
      );

CREATE TABLE "proficiency_t9n" (
          proficiency_id INTEGER NOT NULL REFERENCES "proficiency"(id) ON DELETE CASCADE,
          lang_id INTEGER NOT NULL REFERENCES lang(id),
          name TEXT,
          PRIMARY KEY (proficiency_id, lang_id)
      );

CREATE TABLE project (
          id INTEGER PRIMARY KEY,
          resume_id INTEGER NOT NULL REFERENCES resume(id) ON DELETE CASCADE,
          link TEXT
      );

CREATE TABLE project_t9n (
          project_id INTEGER NOT NULL REFERENCES project(id) ON DELETE CASCADE,
          lang_id INTEGER NOT NULL REFERENCES lang(id),
          name TEXT,
          points TEXT NOT NULL,
          PRIMARY KEY (project_id, lang_id)
      );

CREATE TABLE "resume_t9n" (resume_id INTEGER NOT NULL REFERENCES resume(id) ON DELETE CASCADE, lang_id INTEGER NOT NULL REFERENCES lang(id) ON DELETE CASCADE, salary_sfx VARCHAR, fullname VARCHAR, summary TEXT, residence VARCHAR, PRIMARY KEY (resume_id, lang_id));
