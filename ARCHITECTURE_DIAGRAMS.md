# Architecture & Data Flow Diagrams

## System Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────────┐
│                         USER BROWSER (Frontend)                      │
│  ┌─────────────────────────────────────────────────────────────────┐│
│  │              Next.js React Application                           ││
│  │  ┌──────────────────────────────────────────────────────────┐   ││
│  │  │   Speech Recorder Component                              │   ││
│  │  │   ├─ Audio Recording (MediaRecorder API)                 │   ││
│  │  │   ├─ RAG Toggle (default: enabled)                       │   ││
│  │  │   └─ Results Display (transcript, intent, context)       │   ││
│  │  └──────────────────────────────────────────────────────────┘   ││
│  │                          │                                       ││
│  │              ┌───────────┼───────────┐                           ││
│  │              │                       │                           ││
│  │   ┌──────────▼──────────┐  ┌────────▼──────────┐                ││
│  │   │  API Proxy Route 1  │  │  API Proxy Route 2 │               ││
│  │   │   /transcribe       │  │   /analyze-intent  │               ││
│  │   └──────────┬──────────┘  └────────┬──────────┘                ││
│  │              │                      │                           ││
│  └──────────────┼──────────────────────┼─────────────────────────┘ │
│                 │                      │                            │
│        HTTP/JSON │                      │ HTTP/JSON                 │
│                 │                      │                            │
└─────────────────┼──────────────────────┼────────────────────────────┘
                  │                      │
        ┌─────────▼──────────┐  ┌────────▼──────────┐
        │                    │  │                   │
┌───────┴──────────────┐     │  │  ┌────────────────┴────────────┐
│   GO BACKEND (API)   │     │  │  │   MICROSERVICES             │
│   Port: 8081         │     │  │  │                             │
├──────────────────────┤     │  │  ├─────────────────────────────┤
│ HTTP Server (Gin)    │     │  │  │ Authentication Service      │
├──────────────────────┤     │  │  │ (JWT/OAuth)                 │
│                      │     │  │  │                             │
│ Accessibility API    │◄────┤  │  │ (Handled before reaching    │
│ ┌──────────────────┐ │        │  │  our endpoint)              │
│ │ Transcribe       │ │        │  │                             │
│ │ /transcribe      │ │        │  └─────────────────────────────┘
│ │                  │ │        │
│ │ • Validate audio │ │        │
│ │ • Call Google    │ │        │
│ │   Speech API     │ │        │
│ │ • Return         │ │        │
│ │   transcript     │ │        │
│ └──────────────────┘ │        │
│                      │        │
│ ┌──────────────────┐ │        │
│ │ Analyze Intent   │ │        │
│ │ /analyze-intent  │ │        │
│ │                  │ │        │
│ │ 1. Parse request │ │        │
│ │ 2. Auth check ✓  │ │        │
│ │ 3. Search docs   │ │        │
│ │ 4. Call LLM      │ │        │
│ │ 5. Return intent │ │        │
│ └──────────────────┘ │        │
│                      │        │
│ ┌──────────────────┐ │        │
│ │ Health Check     │ │        │
│ │ /health          │ │        │
│ └──────────────────┘ │        │
│                      │        │
└──────────────────────┘        │
       │                         │
       │ Injects                 │
       │ Services                │
       │                         │
       ├─────────┬───────────┬──┬┘
       │         │           │  │
   ┌───▼──┐  ┌──▼──┐  ┌─────▼──┐
   │Speech│  │RAG  │  │LLM     │
   │Svc   │  │Svc  │  │Service │
   └───┬──┘  └──┬──┘  └────┬───┘
       │        │          │
       │        │          │
       ▼        ▼          ▼
  ┌─────────────────────────────┐
  │   External APIs             │
  ├─────────────────────────────┤
  │ Google Cloud                │
  │ • Speech-to-Text API        │
  │                             │
  │ Gemini                      │
  │ • LLM API                   │
  └─────────────────────────────┘
       ▲        ▲
       │        │
       │     ┌──▼──────────────┐
       │     │ PostgreSQL DB   │
       │     ├─────────────────┤
       │     │ Documents       │
       │     │ Embeddings      │
       │     │ (pgvector)      │
       │     │ Speech history  │
       │     │ User settings   │
       │     └─────────────────┘
       │
       └──────────┐
                  │
           ┌──────▼──────────┐
           │ Cloudflare R2   │
           ├─────────────────┤
           │ Audio files     │
           │ (temporary)     │
           └─────────────────┘
```

## Request/Response Flow Diagram

### Complete Speech-to-Intent Flow with RAG

```
TIME
 │
 │  ┌─────────────────────────────────────────────────────────┐
 │  │ USER PHASE: Speech Input                                │
 │  │ • User clicks "Start Recording"                         │
 │  │ • User speaks request                                   │
 │  │ • User clicks "Stop Recording"                          │
 │  └─────────────────────────────────────────────────────────┘
 │                          │
 │                    [Audio Blob]
 │                          │
 │  ┌─────────────────────────────────────────────────────────┐
 │  │ REQUEST 1: Transcribe (2-5 seconds)                     │
 │  │                                                         │
 │  │  Frontend                   Backend                     │
 │  │  ───────────────────────────────────────               │
 │  │  POST /transcribe ──────────────────>                   │
 │  │  • audio_base64                                        │
 │  │  • audio_mime_type                                     │
 │  │  • language                                            │
 │  │                    Google Speech API                   │
 │  │                    ───────────────                     │
 │  │                    Audio ──────────>                    │
 │  │                    ◄──────── Text                       │
 │  │  <────────────── Response                               │
 │  │  • transcript                                           │
 │  │  • intents (keyword-based)                              │
 │  │                                                         │
 │  │  State Update:                                          │
 │  │  setTranscript("I want billing help")                  │
 │  │  setIntents([{intent: "billing", ...}])                │
 │  │                                                         │
 │  └─────────────────────────────────────────────────────────┘
 │                          │
 │                   [Transcription Complete]
 │                   User sees gray box ✓
 │                          │
 │  ┌─────────────────────────────────────────────────────────┐
 │  │ REQUEST 2: Analyze Intent with RAG (5-8 seconds extra)  │
 │  │ [Only if useRAG = true]                                 │
 │  │                                                         │
 │  │  Frontend                   Backend                     │
 │  │  ───────────────────────────────────────               │
 │  │  POST /analyze-intent ────────────────>                 │
 │  │  • transcript                                           │
 │  │  • use_rag: true                                        │
 │  │  • max_documents: 3                                     │
 │  │                                                         │
 │  │  Handler.AnalyzeIntentWithRAG()                         │
 │  │  │                                                       │
 │  │  ├─> 1. Auth Check                                      │
 │  │  │       Get user context from request                 │
 │  │  │       Verify token ✓                                │
 │  │  │                                                       │
 │  │  ├─> 2. Search Documents (~500ms)                       │
 │  │  │       EmbeddingService.SearchSimilarDocuments(      │
 │  │  │         orgID, transcript, maxDocs)                 │
 │  │  │                                                       │
 │  │  │       PostgreSQL (pgvector)                          │
 │  │  │       ─────────────────────                          │
 │  │  │       • Convert transcript to 3072-dim vector        │
 │  │  │       • Search: SELECT * ORDER BY                   │
 │  │  │         similarity DESC LIMIT 3                     │
 │  │  │       • Return top 3 SimilarDocuments               │
 │  │  │                                                       │
 │  │  │       [Results]                                      │
 │  │  │       {                                              │
 │  │  │         {Title: "Billing Guide",                    │
 │  │  │          Score: 0.96,                                │
 │  │  │          Content: "To check billing..."},            │
 │  │  │         {Title: "Statements",                       │
 │  │  │          Score: 0.92,                                │
 │  │  │          Content: "View your statements..."},        │
 │  │  │         {Title: "Payments",                         │
 │  │  │          Score: 0.88,                                │
 │  │  │          Content: "Payment methods..."}              │
 │  │  │       }                                              │
 │  │  │                                                       │
 │  │  ├─> 3. Build Context String                            │
 │  │  │       buildContextFromSimilarDocuments([docs])      │
 │  │  │                                                       │
 │  │  │       Context = """                                 │
 │  │  │       Relevant documents:                            │
 │  │  │       1. Billing Guide (96% match):                 │
 │  │  │       To check billing, go to...                   │
 │  │  │       [truncated to 500 chars]                       │
 │  │  │                                                       │
 │  │  │       2. Statements (92% match):                    │
 │  │  │       View your statements by...                   │
 │  │  │       [truncated to 500 chars]                       │
 │  │  │                                                       │
 │  │  │       3. Payments (88% match):                      │
 │  │  │       Payment methods include...                    │
 │  │  │       [truncated to 500 chars]                       │
 │  │  │       """                                            │
 │  │  │                                                       │
 │  │  ├─> 4. Call LLM (2-3 seconds)                          │
 │  │  │       LLMService.Complete(CompletionRequest{       │
 │  │  │         Prompt: """                                 │
 │  │  │         You are an accessibility assistant...       │
 │  │  │                                                       │
 │  │  │         User message: I want billing help            │
 │  │  │                                                       │
 │  │  │         Relevant documents:                          │
 │  │  │         [context string from step 3]                │
 │  │  │         """                                          │
 │  │  │       })                                             │
 │  │  │                                                       │
 │  │  │       Gemini API                                     │
 │  │  │       ──────────                                     │
 │  │  │       • Process prompt                              │
 │  │  │       • Generate response with context              │
 │  │  │       • Return JSON with intent                     │
 │  │  │                                                       │
 │  │  │       [LLM Response]                                 │
 │  │  │       {                                              │
 │  │  │         "primary_intent": "Billing inquiry",         │
 │  │  │         "suggested_intents": [                       │
 │  │  │           "View statements",                         │
 │  │  │           "Check invoices"                           │
 │  │  │         ],                                           │
 │  │  │         "clarifying_questions": [],                  │
 │  │  │         "requires_clarification": false              │
 │  │  │       }                                              │
 │  │  │                                                       │
 │  │  ├─> 5. Build Response                                  │
 │  │  │       IntentResponse{                                │
 │  │  │         PrimaryIntent: "Billing inquiry",            │
 │  │  │         SuggestedIntents: [...],                     │
 │  │  │         RAGContext: context_string_from_step_3       │
 │  │  │       }                                              │
 │  │  │                                                       │
 │  │  ├─> 6. Return Response                                 │
 │  │  │       Response { data: {...} } 200 OK               │
 │  │  │                                                       │
 │  │  <────────────── Response                               │
 │  │  • primary_intent                                       │
 │  │  • suggested_intents                                    │
 │  │  • rag_context                                          │
 │  │                                                         │
 │  │  Frontend Update:                                       │
 │  │  setPrimaryIntent("Billing inquiry")                   │
 │  │  setIntents([...])                                      │
 │  │  setRagContext(context_string)                         │
 │  │                                                         │
 │  └─────────────────────────────────────────────────────────┘
 │                          │
 │                [RAG Analysis Complete]
 │           User sees all results:
 │           • Transcript (gray) ✓
 │           • Primary intent (green) ✓
 │           • Suggested intents (blue) ✓
 │           • RAG context (purple) ✓
 │                          │
 │                    [Total: ~8-10 sec]
 │                          │
 ▼
```

## Error Flow Diagram

```
┌─────────────────────────────────────────────┐
│ Error Handling & Graceful Degradation       │
└─────────────────────────────────────────────┘
                       │
        ┌──────────────┼──────────────┐
        │              │              │
        ▼              ▼              ▼
    ┌────────┐  ┌────────────┐  ┌────────────┐
    │Transcribe      RAG      │LLM Fails
    │Fails     │Search Fails │
    └────┬────┘  └─────┬──────┘  └─────┬──────┘
         │             │              │
         │             │              │
    ┌────▼─────┐  ┌────▼──────┐  ┌────▼──────┐
    │ BLOCKING  │  │NON-BLOCKING│  │NON-BLOCKING
    │           │  │(Enhancement)  │(Enhancement)
    │User sees  │  │           │  │           │
    │error      │  │Continue   │  │Continue   │
    │message    │  │without    │  │without    │
    │Suggest    │  │RAG context│  │LLM analysis
    │recording  │  │Show basic │  │Fall back to
    │again      │  │keyword    │  │keyword-based
    │           │  │intents    │  │intents
    └───────────┘  └───────────┘  └───────────┘


Scenarios:

1. Transcribe fails (Google API down):
   ❌ Show error: "Couldn't hear you clearly"
   → User can retry

2. RAG search fails (DB error):
   ✅ Transcription succeeds
   ✅ LLM still analyzes without context
   ✅ User gets results (just less context)

3. LLM fails (Gemini quota exceeded):
   ✅ Transcription succeeds
   ✅ RAG search succeeds
   ✅ Fall back to keyword-based intents
   ✅ Show context but skip LLM analysis

4. Auth fails (User not logged in):
   ✅ Transcription succeeds (public)
   ❌ Intent analysis fails silently
   ✅ User sees transcript but no intent
   → Non-blocking, user still gets transcription
```

## Component State Flow Diagram

```
┌────────────────────────────────────────────┐
│ Speech Recorder Component State Management │
└────────────────────────────────────────────┘

Initial State:
{
  isRecording: false
  isTranscribing: false
  transcript: ""
  intents: []
  error: ""
  useRAG: true
  ragContext: ""
  primaryIntent: ""
}

             ↓ Click "Start Recording"
        
{
  isRecording: true ✓
}

             ↓ Microphone Permission
        
{
  isRecording: true
  browserSupported: true ✓
}

             ↓ User speaks...

             ↓ Click "Stop Recording"
        
{
  isRecording: false
  isTranscribing: true ✓
  transcript: ""
  intents: []
  error: ""
  ragContext: ""
  primaryIntent: ""
}

             ↓ transcribeAudio() executes
        
             ├─> File reader converts to base64
             ├─> POST /transcribe
             └─> Response arrives (2-5 sec)
        
{
  isTranscribing: true
  transcript: "I need help with billing" ✓
  intents: [{intent: "billing", ...}] ✓
}

             ↓ if (transcript && useRAG)
        
{
  isTranscribing: true
}

             ↓ analyzeIntentWithRAG() executes
        
             ├─> POST /analyze-intent
             └─> Response arrives (3-5 sec more)
        
{
  isTranscribing: false ✓
  primaryIntent: "Billing inquiry" ✓
  intents: [{intent: "View statements", ...}] ✓
  ragContext: "1. Billing Guide (96%)..." ✓
}

             ↓ Component renders results
        
┌─────────────────────────────────────────┐
│ ✓ Transcript (gray)                     │
│ ✓ Primary Intent (green)                │
│ ✓ Suggested Intents (blue)              │
│ ✓ RAG Context (purple)                  │
│ ☑ Use RAG checkbox                      │
│ [Start Recording] button                │
└─────────────────────────────────────────┘

             ↓ User can click "Start Recording" again
```

## Service Dependency Diagram

```
┌──────────────────────────────────────────┐
│ Accessibility Handler Dependencies       │
└──────────────────────────────────────────┘

Accessibility Handler
├─> (1) SpeechService
│       ├─ TranscribeSpeech(audio, language)
│       └─ → transcript, intents
│
├─> (2) EmbeddingService
│       ├─ SearchSimilarDocuments(orgID, text, limit)
│       └─ → []*SimilarDocument
│
├─> (3) RAGService (prepared for future)
│       ├─ Chat(ctx, request)
│       ├─ GetSession(ctx, id)
│       ├─ ListSessions(ctx, orgID)
│       └─ GetSessionHistory(ctx, sessionID)
│
├─> (4) LLMService
│       ├─ Complete(ctx, CompletionRequest)
│       └─ → *CompletionResponse
│
└─> (5) Logger
        ├─ Info(msg)
        ├─ Error(msg, err)
        └─ Debug(msg)

Dependency Injection (provider.go):
├─> Register all services
├─> Create Handler with 5 parameters
└─> Handler initialized and ready


Usage Flow:
┌────────────────────────────────────┐
│ HTTP Request arrives at endpoint   │
└────────────┬───────────────────────┘
             │
    ┌────────▼────────┐
    │ Handler method  │
    │ (has access to  │
    │  all 5 services)│
    └────────┬────────┘
             │
        ┌────┼────────────────┐
        │    │                │
        ▼    ▼                ▼
    SpeechSvc  EmbeddingSvc  LLMSvc
        │         │             │
    Google Cloud  PostgreSQL   Gemini
    Speech API    (pgvector)    API
```

---

These diagrams visualize:
1. **System Architecture** - How all components connect
2. **Request/Response Flow** - Step-by-step with timing
3. **Error Handling** - What happens when services fail
4. **Component State** - React state transitions
5. **Service Dependencies** - DI container setup

Use these diagrams to:
- Understand the system architecture
- Debug issues by tracing the flow
- Explain to team members
- Plan future enhancements
