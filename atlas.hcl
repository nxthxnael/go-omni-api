env "local" {
  # Natively read my Ent schema directly
  src = "ent://ent/schema"

  # the live target database where tables are built (for now it's also pointing to my local database)
  url = getenv("MIGRATION_URL")

  # the sandbox database used to calculate changes
  dev = getenv("LOCAL_POSTGRESQL")

  migration {
    dir = "file://ent/migrate/migrations"
  }
}
