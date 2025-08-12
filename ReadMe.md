## High-Performance Concurrent Web Crawler

**Focus Areas:**

- Goroutines and channels
- Worker pools
- Synchronization (sync.Mutex, sync.Map)
- Context-based cancellation
- Graceful shutdown
- Light database integration (SQLite)

**Requirements:**

- Accept a starting URL and maximum crawl depth from CLI.
- Fetch URLs concurrently using goroutines and channels.
- Implement a worker pool with configurable size.
- Avoid duplicate crawls with a thread-safe data structure.
- Respect robots.txt and apply rate-limiting per domain.
- Store results (URL, title, word count) in SQLite.
- Gracefully handle SIGINT/SIGTERM shutdown.

**Hints:**

- Use `context.WithCancel` to manage cancellation on shutdown.
- Consider `sync.Map` or a mutex-locked map for deduplication.
- Use `golang.org/x/net/html` to parse HTML titles and links.
- Leverage `cobra` for CLI arguments parsing.

---
