// The drivers this app can use; .env picks one of each.
package main

import (
	_ "go.vel.build/velocity/cache/memory"
	_ "go.vel.build/velocity/cache/redis"
	_ "go.vel.build/velocity/db/postgres"
	_ "go.vel.build/velocity/db/sqlite"
	_ "go.vel.build/velocity/storage/local"
)
