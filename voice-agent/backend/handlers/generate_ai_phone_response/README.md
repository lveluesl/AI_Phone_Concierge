# Phone Chat

During the phone call response:

### How to use it

Request structure for chat:

```
{
  "sessionId": "session123",
  "text": "Hello, how are you?",
  "memory": [...],
  "operation": "chat"  // the default is "chat" (can be omitted)
}
```

Response structure for chat:

```
{
  "message": {
    "id": "...",
    "role": "USER",
    "content": {"text": {"text": "User input"}},
    "createdAt": "..."
  },
  "reply": {
    "id": "...",
    "role": "AI",
    "content": {"text": {"text": "ai-generated response"}},
    "createdAt": "..."
  },
  "generationTimeMs": 1234,
  "usedFallback": false
}
```

# Summarize Transcript

After phone call generate the summary from transcript:

### How to use it

Request structure:

```
{
  "sessionId": "session123",
  "text": "End conversation",
  "memory": [
    {"role": "USER", "content": {"text": {"text": "Hello"}}},
    {"role": "AI", "content": {"text": {"text": "Hi there!"}}}
  ],
  "operation": "summarize"
}
```

Response structure:

```
{
  "generationTimeMs": 1234,
  "usedFallback": false,
  "summary": {
    "id": "...",
    "callId": "session123",
    "text": "....",
    "confidence": 1.0,
    "summary": {
      "names": [],
      "dates": [],
      "amounts": []
    },
    "createdAt": "2025-10-16T..."
  }
}
```

# Format for memory structure

Example:

```
"memory": [
    {
      "role": "USER",
      "content": {
        "text": {
          "text": "What the user has said ..."
        }
      }
    },
    {
      "role": "AI",
      "content": {
        "text": {
          "text": "What the agent has said ..."
        }
      }
    }
  ],
```
