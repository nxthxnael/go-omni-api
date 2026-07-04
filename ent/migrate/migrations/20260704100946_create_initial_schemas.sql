-- Create "users" table
CREATE TABLE "public"."users" (
  "id" uuid NOT NULL,
  "deleted_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "first_name" character varying NOT NULL,
  "last_name" character varying NOT NULL,
  "email" character varying NOT NULL,
  "password" character varying NOT NULL,
  "avatar" character varying NULL,
  PRIMARY KEY ("id")
);
-- Create index "users_email_key" to table: "users"
CREATE UNIQUE INDEX "users_email_key" ON "public"."users" ("email");
-- Create "tags" table
CREATE TABLE "public"."tags" (
  "id" uuid NOT NULL,
  "deleted_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "name" character varying NOT NULL,
  "colour" character varying NULL,
  "user_tag" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "tags_users_tag" FOREIGN KEY ("user_tag") REFERENCES "public"."users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "tasks" table
CREATE TABLE "public"."tasks" (
  "id" uuid NOT NULL,
  "deleted_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "title" character varying NOT NULL,
  "description" character varying NULL,
  "is_completed" boolean NOT NULL DEFAULT false,
  "user_task" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "tasks_users_task" FOREIGN KEY ("user_task") REFERENCES "public"."users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "task_tag" table
CREATE TABLE "public"."task_tag" (
  "task_id" uuid NOT NULL,
  "tag_id" uuid NOT NULL,
  PRIMARY KEY ("task_id", "tag_id"),
  CONSTRAINT "task_tag_tag_id" FOREIGN KEY ("tag_id") REFERENCES "public"."tags" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "task_tag_task_id" FOREIGN KEY ("task_id") REFERENCES "public"."tasks" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
