Problem: Agent Memory Storage Path Ignored

Developers building agentic AI systems often encounter a frustrating issue where memory components within agent frameworks disregard custom storage path settings. Instead, they default to predefined, often system-dependent, locations. This lack of control over where agent memory is persisted complicates several critical aspects: data management, security compliance (especially for sensitive information), and seamless integration into existing infrastructure that requires specific storage configurations (e.g., shared network drives, specific Docker volume mounts, cloud storage buckets). This directly affects developers who need precise control over their agent's data persistence for operational and compliance reasons.

Why this project shape/stack was chosen:

This prototype is a lightweight Go service designed to act as a *Memory Persistence Proxy*. It provides a clear, HTTP-based interface for agents to store and retrieve memory, while abstracting the actual storage location. Go was chosen for its excellent concurrency primitives, small binary size, and ease of deployment, making it suitable for a background service that can be easily integrated into various agent frameworks (regardless of their implementation language). The HTTP interface ensures it's provider-agnostic and language-agnostic.

Setup and Usage Instructions (Zero API Keys Required):

1.  **Build the service:**
    ```bash
    go build -o memory-proxy main.go
    ```

2.  **Run the service with a custom memory path:**
    ```bash
    ./memory-proxy --path /tmp/my_agent_memories
    ```
    (Replace `/tmp/my_agent_memories` with your desired storage directory. Ensure the directory exists and the service has write permissions.)

    By default, if `--path` is not provided, it will use `./agent_memory_data`.

3.  **Interact with the service (e.g., using `curl`):**

    *   **Store Memory (POST /memory/{agentID})**:
        ```bash
        curl -X POST -H "Content-Type: application/json" -d '{"timestamp": "2023-10-27T10:00:00Z", "event": "user_query", "content": "What is the capital of France?"}' http://localhost:8080/memory/agent_alpha
        ```
        This will store the JSON payload in `/tmp/my_agent_memories/agent_alpha/memory_1.json` (or similar, depending on timestamp).

    *   **Retrieve All Memory for an Agent (GET /memory/{agentID})**:
        ```bash
        curl http://localhost:8080/memory/agent_alpha
        ```

    *   **Retrieve Specific Memory Entry (GET /memory/{agentID}/{memoryID})**:
        (First, store some memory to get an `memoryID` from the response or by inspecting the directory)
        ```bash
        curl http://localhost:8080/memory/agent_alpha/memory_1.json
        ```

    *   **Delete All Memory for an Agent (DELETE /memory/{agentID})**:
        ```bash
        curl -X DELETE http://localhost:8080/memory/agent_alpha
        ```

    *   **Delete Specific Memory Entry (DELETE /memory/{agentID}/{memoryID})**:
        ```bash
        curl -X DELETE http://localhost:8080/memory/agent_alpha/memory_1.json
        ```

No optional real-LLM adapter exists as this problem is purely about memory persistence and orchestration, not LLM interaction or processing. The service simply stores and retrieves JSON payloads provided by the agent.
