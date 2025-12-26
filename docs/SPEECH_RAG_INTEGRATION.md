# Speech-to-Text with RAG Integration

This document explains how the speech-to-text accessibility feature integrates with the Retrieval-Augmented Generation (RAG) system to provide context-aware intent analysis.

## Overview

The accessibility feature for users with aphasia now uses RAG to match speech input against your knowledge base and provide intelligent intent analysis powered by Gemini LLM.

### Architecture

```
User Speech Input
    ↓
Google Cloud Speech-to-Text API (converts audio to text)
    ↓
Transcript
    ↓
EmbeddingService.SearchSimilarDocuments (find relevant docs)
    ↓
Document Context (top 3 results)
    ↓
Gemini LLM (analyze intent with context)
    ↓
Intent Analysis + Suggestions
    ↓
Frontend Display
```

## Components

### Backend

#### Speech Transcription
- **Endpoint**: `POST /api/accessibility/transcribe`
- **Service**: `SpeechService`
- **Provider**: Google Cloud Speech-to-Text API
- **Audio Format**: WebM/Opus codec (8000-16000 Hz)
- **Response**: Transcript + initial intent suggestions

#### Intent Analysis with RAG
- **Endpoint**: `POST /api/accessibility/analyze-intent`
- **Services**: 
  - `EmbeddingService` - searches documents by semantic similarity
  - `LLMService` - Gemini 2.0 Flash for intent analysis
  - `RAGService` - available for future session management
- **Input**: 
  ```json
  {
    "transcript": "I want to check my account balance",
    "use_rag": true,
    "max_documents": 3
  }
  ```
- **Output**:
  ```json
  {
    "data": {
      "primary_intent": "Account balance inquiry",
      "suggested_intents": ["View account", "Check funds"],
      "rag_context": "Documents retrieved about account management...",
      "clarifying_questions": []
    }
  }
  ```

### Frontend

#### Speech Recorder Component
- **Path**: `components/accessibility/speech-recorder.tsx`
- **Features**:
  - Audio recording with browser microphone API
  - Real-time transcription
  - RAG context toggle (enabled by default)
  - Display of:
    - Original transcript
    - Primary intent with RAG context
    - Suggested intents
    - Knowledge base context used

#### API Proxies
- `app/api/accessibility/transcribe/route.ts` - Proxy to backend transcribe endpoint
- `app/api/accessibility/analyze-intent/route.ts` - Proxy to backend analyze-intent endpoint

## How It Works

### 1. User Records Speech
- User clicks "Start Recording" button
- Browser requests microphone permission
- Audio is captured in WebM/Opus format

### 2. Transcription
- Audio is sent to backend `/transcribe` endpoint
- Google Cloud Speech-to-Text converts audio to text
- Initial intent keywords are extracted

### 3. RAG-Enhanced Intent Analysis
If user has enabled RAG (default):
1. **Document Search**: Transcript is embedded and searched against knowledge base
2. **Context Retrieval**: Top 3 most similar documents are retrieved with relevance scores
3. **LLM Analysis**: Transcript + document context sent to Gemini LLM
4. **Intent Generation**: LLM returns structured intent with reasoning
5. **Response**: Primary intent, suggestions, and context sent to frontend

### 4. Frontend Display
- Transcript is displayed in a gray box
- Primary intent from RAG is shown in green
- Suggested intents shown in blue
- Knowledge base context shown in purple

## Configuration

### Backend Environment Variables
```bash
GOOGLE_CLOUD_API_KEY=<your-google-cloud-api-key>
LLM_PROVIDER=gemini
GEMINI_API_KEY=<your-gemini-api-key>
```

### Feature Flags
- **RAG Enabled**: Default `true` - set `use_rag: false` in request to disable
- **Max Documents**: Default `3` - adjust with `max_documents` parameter (1-10 recommended)

## API Endpoints

### POST /api/accessibility/transcribe
**Public endpoint** - No authentication required

Request:
```json
{
  "audio_base64": "<base64-encoded-audio>",
  "audio_mime_type": "audio/webm",
  "language": "en-US"
}
```

Response:
```json
{
  "data": {
    "transcript": "I want to check my account",
    "intents": [
      {"intent": "account inquiry", "confidence": 0.85}
    ]
  }
}
```

### POST /api/accessibility/analyze-intent
**Requires authentication** - Must have valid auth context

Request:
```json
{
  "transcript": "How do I reset my password?",
  "use_rag": true,
  "max_documents": 3
}
```

Response:
```json
{
  "data": {
    "primary_intent": "Password reset request",
    "suggested_intents": [
      "Account recovery",
      "Security settings"
    ],
    "rag_context": "Relevant documents about password management:\n1. Password Reset Guide (98% match)..."
  }
}
```

### GET /api/accessibility/health
**Public endpoint** - Health check

Response:
```json
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

## Testing

### Manual Testing with cURL

1. **Transcribe audio:**
```bash
curl -X POST http://localhost:3000/api/accessibility/transcribe \
  -H "Content-Type: application/json" \
  -d '{
    "audio_base64": "<base64-audio>",
    "audio_mime_type": "audio/webm",
    "language": "en-US"
  }'
```

2. **Analyze intent with RAG:**
```bash
curl -X POST http://localhost:8080/api/accessibility/analyze-intent \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-auth-token>" \
  -d '{
    "transcript": "I need help with billing",
    "use_rag": true,
    "max_documents": 3
  }'
```

### End-to-End Flow
1. Navigate to accessibility feature in your app
2. Click "Start Recording"
3. Speak your request clearly (e.g., "How do I check my billing history?")
4. Click "Stop Recording"
5. Wait for transcription and RAG analysis
6. View results:
   - Transcript appears in gray box
   - Primary intent appears in green
   - Relevant documents appear in purple section
   - Suggested intents appear in blue

## Performance Considerations

- **Transcription**: ~2-5 seconds depending on audio length
- **RAG Search**: ~500ms (database vector search)
- **LLM Analysis**: ~2-3 seconds (Gemini API call)
- **Total**: ~5-10 seconds end-to-end

### Optimization Tips
- Reduce `max_documents` from 3 to 2 if latency is critical
- Disable RAG (`use_rag: false`) for faster transcription-only mode
- Cache frequently asked questions in your knowledge base

## Error Handling

### Transcription Errors
- **Microphone not available**: Browser shows permission error
- **Invalid audio format**: Backend returns 400 Bad Request
- **Audio too short**: Backend returns 400 Bad Request (min ~0.5 seconds)

### Intent Analysis Errors
- **No similar documents found**: LLM still analyzes transcript without context
- **LLM service unavailable**: Falls back to keyword-based intent suggestions
- **Authentication failed**: Returns 401 Unauthorized

## Accessibility Features

- Voice input for users with motor or dexterity impairments
- Context-aware intent analysis helps users with communication disorders
- Clear, readable text and visual feedback
- RAG toggle allows users to control feature usage

## Future Enhancements

1. **Multi-language support**: Extend RAG and LLM to other languages
2. **Custom vocabulary**: Add user-specific terms to RAG knowledge base
3. **Session persistence**: Store speech history using RAGService sessions
4. **Feedback loop**: Users can rate intent accuracy to improve future analysis
5. **Offline mode**: Cache frequently used documents for offline transcription

## Troubleshooting

### "No documents found" in RAG context
- Check that your knowledge base has relevant documents
- Verify embeddings are generated for all documents
- Try with simpler/more specific search terms

### Intent analysis takes too long
- Reduce `max_documents` parameter
- Check network latency to backend
- Verify Gemini API quota is available

### Microphone not detected
- Check browser permissions (Chrome: Settings → Privacy → Microphone)
- Ensure microphone is not in use by another application
- Try a different browser (Chrome, Firefox, Safari, Edge all supported)

### "Permissions-Policy header" errors
- Ensure `Permissions-Policy: microphone=(self)` is set in response headers
- Check that domain is HTTPS (required for microphone access)

## Related Documentation

- [Speech-to-Text Architecture](./docs/01-getting-started.md#speech-to-text)
- [RAG Integration Guide](./docs/05-making-api-requests.md)
- [Authentication & Authorization](./docs/03-permissions-and-roles.md)
- [LLM Configuration](./docs/api-development.md#llm-services)
