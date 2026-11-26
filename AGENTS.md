Review this entire repository as if you were doing a senior engineer code review.

Focus on:
1. Architecture and package boundaries
2. Go idioms and code quality
3. Error handling
4. Context propagation and cancellation
5. Concurrency / goroutine leaks
6. Kubernetes client usage
7. Security issues
8. Observability
9. Testability
10. Over-engineering or unnecessary abstractions

Do not modify anything yet.

First:
- understand the repository structure
- identify the main execution flows
- rank findings by severity: Critical / High / Medium / Low
- reference exact files and functions
- explain why each issue matters
- propose concrete fixes

Finally, give me an overall assessment:
Junior / Mid / Senior / Staff-level code quality.