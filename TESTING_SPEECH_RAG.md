# Testing the Speech-to-Text RAG Integration

## Quick Start Testing

### Prerequisites
- Backend running: `./bin/main` (port 8080)
- Frontend running: `npm run dev` or `pnpm dev` (port 3000)
- Microphone available on your device
- Google Cloud Speech API credentials configured
- Gemini API key configured
- PostgreSQL with vectors populated

### Test 1: Basic Transcription (No RAG)

1. Navigate to accessibility feature in frontend
2. Disable "Use Knowledge Base (RAG)" checkbox
3. Click "Start Recording"
4. Say: "Help me with my account"
5. Click "Stop Recording"
6. **Expected**: 
   - Transcript appears in gray box
   - Suggested intents appear in blue (keyword-based)
   - NO RAG context shown
   - Result in ~2-5 seconds

### Test 2: RAG-Enhanced Intent Analysis

1. Navigate to accessibility feature in frontend
2. **Enable** "Use Knowledge Base (RAG)" checkbox
3. Click "Start Recording"
4. Say: "How do I check my billing history?"
5. Click "Stop Recording"
6. **Expected**:
   - Transcript appears in gray box (~2-5 sec)
   - Primary intent appears in green box (~5-10 sec total)
   - Knowledge base context appears in purple box
   - Context should reference relevant billing documents
   - Suggested intents appear in blue

### Test 3: Error Handling - No Documents Found

1. Enable RAG
2. Click "Start Recording"
3. Say: "Xyzzy flibbertigibbet quantum wobbly"
4. Click "Stop Recording"
5. **Expected**:
   - Transcription succeeds
   - LLM still analyzes (without RAG context)
   - Primary intent appears
   - RAG context box empty or shows "no similar documents"
   - No error shown to user

### Test 4: Authentication Required for Intent Analysis

1. **Logout** of your app
2. Enable RAG
3. Click "Start Recording"
4. Say: "Test message"
5. Click "Stop Recording"
6. **Expected**:
   - Transcription succeeds (public endpoint)
   - Intent analysis fails silently (requires auth)
   - No error shown (graceful degradation)
   - Console shows 401 error for analyze-intent

### Test 5: Audio Quality Variations

Test with different audio inputs:

**5a. Clear audio**
- Say: "I want to reset my password"
- Expected: Accurate transcript + relevant billing intent

**5b. Background noise**
- Record with ambient noise
- Say: "Account settings" 
- Expected: Transcript less accurate but RAG context still relevant

**5c. Fast speech**
- Say quickly: "Show me my statements"
- Expected: Partial transcript but RAG still finds relevant context

**5d. Quiet speech**
- Say quietly: "Help"
- Expected: Short transcript but LLM infers intent from RAG context

### Test 6: RAG Context Quality

1. Enable RAG
2. Record: "What's your refund policy?"
3. **Expected**:
   - If you have refund docs in knowledge base: purple box shows them
   - If no refund docs: LLM still generates intent without context
   - Context shows document relevance scores (0.90 = 90% match)

## Advanced Testing

### Test 7: Backend Logs Inspection

Monitor backend logs while testing:
```bash
# Watch backend logs
tail -f /tmp/backend.log

# Watch for:
# - "Searching similar documents" + count returned
# - "Building RAG context" + document count
# - "Calling LLM for intent" 
# - Any errors in RAG or LLM calls
```

### Test 8: API Response Verification

Using browser DevTools Network tab:

1. Record a message
2. Open DevTools (F12)
3. Go to Network tab
4. Find `/api/accessibility/analyze-intent` request
5. Click on it → Response tab
6. **Expected**:
   ```json
   {
     "data": {
       "primary_intent": "...",
       "suggested_intents": [...],
       "rag_context": "..."
     }
   }
   ```

### Test 9: Load Testing - Multiple Intents

1. Record 5 different messages quickly:
   - "Check my balance"
   - "What's my credit limit?"
   - "Update my address"
   - "View my transactions"
   - "Cancel my subscription"

2. **Expected**:
   - All should process successfully
   - Each should find relevant RAG context
   - Frontend handles multiple requests gracefully

## Performance Testing

### Test 10: Measure Response Times

1. Open browser DevTools → Timing tab
2. Record and time each step:
   - Transcription: ___ ms (should be 2000-5000ms)
   - RAG analysis: ___ ms (should be 5000-10000ms total)
   - Rendering: ___ ms (should be <100ms)

### Test 11: Large Knowledge Base

If you have 1000+ documents:

1. Enable RAG
2. Record: "Generic term that matches many docs"
3. **Expected**:
   - Still finds top 3 most relevant
   - Still completes in ~5-10 seconds
   - No timeout errors

## Edge Cases

### Test 12: Very Long Message
- Record: Long monologue (30+ seconds)
- Expected: All processed, context still relevant

### Test 13: Multiple Languages
- Record in non-English language (if supported)
- Expected: Transcription may be rough, but RAG context helps intent

### Test 14: Technical Jargon
- Record: "SQL injection vulnerability in API endpoint"
- Expected: RAG finds technical docs, LLM understands security term

## Console Output Verification

Open browser console (F12) and look for these logs during a test:

```javascript
// Should see approximately:
[Frontend] Response status: 200
[Frontend] Response text: {"data":{...}}
[Frontend] Intent analysis response status: 200
[Frontend] Intent analysis response: {"data":{"primary_intent":"...","rag_context":"..."}}
```

Red errors indicate issues to investigate.

## Troubleshooting Common Issues

### Issue: Transcription succeeds but intent analysis doesn't show

**Check**:
1. Are you authenticated? (Check auth cookie/token in DevTools)
2. Is backend running? (Check `/api/accessibility/health`)
3. Are there errors in console? (Check for 401, 500, etc.)
4. Is RAG enabled? (Check checkbox is checked)

**Solution**:
- Enable RAG checkbox
- Login if logged out
- Check backend logs: `tail -f /tmp/backend.log`

### Issue: RAG context empty but primary intent shows

**This is OK!** Means:
- No similar documents found in knowledge base
- LLM still analyzed transcript without context
- This is graceful degradation

**To fix**:
- Add more documents to knowledge base
- Ensure embeddings are generated
- Try more specific search terms

### Issue: Slow response times (>15 seconds)

**Check**:
1. Network latency (open DevTools Network tab)
2. LLM API quota (check Gemini dashboard)
3. Database performance (vector search slow?)
4. Backend CPU/memory usage

**Solution**:
- Reduce `max_documents` from 3 to 2
- Disable RAG while investigating
- Check backend logs for bottlenecks

### Issue: Microphone permission denied

**Check**:
1. Browser permissions (Chrome: Settings → Privacy → Microphone)
2. HTTPS required (localhost OK, but production needs HTTPS)
3. Another app using microphone?

**Solution**:
- Grant microphone permission in browser
- Restart browser
- Check OS microphone settings

## Success Criteria

Test is **PASSED** if:

✅ Transcription works (with or without RAG)
✅ RAG context appears when documents match
✅ Primary intent is meaningful
✅ No unhandled errors in console
✅ Response times <15 seconds
✅ Works with different audio quality
✅ Graceful degradation if services unavailable
✅ User sees helpful feedback at each step

## Automation Testing (Future)

Once manual testing passes, consider:
1. Record test audio fixtures
2. Create automated E2E tests with Cypress/Playwright
3. Monitor RAG context relevance (compare expected vs actual)
4. Performance regression testing

## Support & Questions

If something doesn't work:
1. Check backend logs: `tail -f /tmp/backend.log`
2. Check browser console (F12)
3. Check Network tab for API response details
4. Verify all services running and configured
