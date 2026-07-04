env "local" {
  # Natively read my Ent schema directly
  src = "ent://ent/schema"

  # read my cpnnection string from the .env doc
  dev = getenv("LOCAL_POSTGRESQL")

  migration {
    dir = "file://ent/migrate/migrations"
  }
}
