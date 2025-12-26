# Deployment Checklist - Speech-to-Text RAG Integration

## Pre-Deployment Verification (15 minutes)

### Backend Checks
- [ ] Backend compiles without errors
  ```bash
  cd go-b2b-starter
  go build -o bin/main src/main/main.go
  # Should complete with no errors
  ```

- [ ] All accessibility endpoints registered
  ```bash
  grep -E "POST.*analyze-intent|POST.*transcribe|GET.*health" /tmp/backend.log
  # Should show 3 routes
  ```

- [ ] Services are injected correctly
  ```bash
  ./bin/main 2>&1 | grep -i "accessibility\|service"
  # Should show no errors about missing dependencies
  ```

- [ ] Health check responds
  ```bash
  curl http://localhost:8081/api/accessibility/health
  # Should return: {"status":"healthy",...}
  ```

### Frontend Checks
- [ ] Component compiles without errors
  ```bash
  cd next_b2b_starter
  npm run build # or pnpm build
  # Should complete with no errors
  ```

- [ ] No TypeScript errors in speech-recorder.tsx
  ```bash
  # VS Code should show 0 errors
  # Or run: npx tsc --noEmit components/accessibility/speech-recorder.tsx
  ```

- [ ] API proxy routes configured
  ```bash
  grep -r "analyze-intent" app/api/accessibility/
  # Should find both route files
  ```

- [ ] Frontend starts without errors
  ```bash
  npm run dev # or pnpm dev
  # Should start on port 3000 with no errors
  ```

### Integration Checks
- [ ] Backend and frontend can communicate
  ```bash
  curl http://localhost:3000/api/accessibility/health
  # Frontend proxy should forward to backend health
  ```

- [ ] Microphone permission works (manual test)
  - [ ] Navigate to app in browser
  - [ ] Try to use speech feature
  - [ ] Permission dialog should appear
  - [ ] Can grant or deny

- [ ] Basic transcription works (manual test)
  - [ ] Record a 5-second audio
  - [ ] Should see transcript within 10 seconds
  - [ ] No errors in browser console

- [ ] RAG context appears (manual test)
  - [ ] Ensure you have documents in knowledge base
  - [ ] Use a query that matches your docs
  - [ ] Should see RAG context in purple box
  - [ ] Primary intent should appear in green box

## Deployment Steps

### Step 1: Backend Deployment (5 minutes)
```bash
# Stop old backend
pkill -f "bin/main" || true

# Navigate to backend
cd /home/sandbox/production-saas-starter/go-b2b-starter

# Build
go build -o bin/main src/main/main.go

# Start
./bin/main > /tmp/backend.log 2>&1 &

# Verify
sleep 2
curl http://localhost:8081/api/accessibility/health

# Expected: {"status":"healthy",...}
```

### Step 2: Frontend Deployment (5 minutes)
```bash
# Navigate to frontend
cd /home/sandbox/production-saas-starter/next_b2b_starter

# Build
npm run build # or pnpm build

# Start
npm start # or pnpm start
# OR for development:
npm run dev # or pnpm dev

# Verify
sleep 2
curl http://localhost:3000/api/accessibility/health
```

### Step 3: Post-Deployment Verification (10 minutes)

#### Backend Health
```bash
# Check process is running
ps aux | grep "bin/main" | grep -v grep
# Should show one process

# Check logs for errors
tail -20 /tmp/backend.log
# Should show no ERROR messages

# Test health endpoint
curl http://localhost:8081/api/accessibility/health
# Should return 200 OK

# Test endpoints exist
curl http://localhost:8081/api/accessibility/health -v 2>&1 | grep "200 OK"
```

#### Frontend Health
```bash
# Check Next.js is running
ps aux | grep "next" | grep -v grep
# Should show Node process

# Test health check via frontend proxy
curl http://localhost:3000/api/accessibility/health
# Should return 200 OK

# Navigate to feature in browser
# http://localhost:3000 → accessibility feature
# Should load without errors
```

#### Integration Health
```bash
# Test transcription endpoint via frontend
# Use browser DevTools Network tab to monitor

# Test intent analysis endpoint
# Check browser console for [Frontend] logs

# Record a test message and verify all steps
```

## Post-Deployment Testing (20 minutes)

### Test 1: Transcription Only (3 minutes)
- [ ] Disable RAG toggle
- [ ] Record: "Check my account"
- [ ] Verify transcript appears in gray box
- [ ] Verify no RAG context shown
- [ ] Verify no primary intent shown
- [ ] Total time: <5 seconds

### Test 2: Full RAG Flow (5 minutes)
- [ ] Enable RAG toggle (should be default)
- [ ] Record: Query matching your knowledge base
- [ ] Verify transcript in gray box (2-5 sec)
- [ ] Verify primary intent in green box (5-10 sec)
- [ ] Verify RAG context in purple box
- [ ] Verify suggested intents in blue boxes

### Test 3: Error Handling (5 minutes)
- [ ] Logout user
- [ ] Try to analyze intent
- [ ] Transcription should work
- [ ] Intent analysis should fail silently
- [ ] No error shown to user

### Test 4: Performance (3 minutes)
- [ ] Use DevTools Timing to measure:
  - [ ] Transcription time: <5 sec
  - [ ] RAG analysis time: <5 sec
  - [ ] Total: <10 sec
- [ ] If slower, check:
  - [ ] Network latency
  - [ ] Backend CPU usage
  - [ ] Database performance

### Test 5: Edge Cases (4 minutes)
- [ ] Very long audio (30+ seconds)
- [ ] Quiet audio (hard to transcribe)
- [ ] Technical terminology
- [ ] Multiple languages (if supported)
- [ ] Generic queries (may find no documents)

## Rollback Plan (Just in Case)

If something goes wrong:

### Rollback Backend
```bash
# Kill backend
pkill -f "bin/main"

# Restore previous version
# Option 1: Rebuild old code if you have it
git checkout HEAD~1 -- src/api/accessibility/
go build -o bin/main src/main/main.go

# Option 2: Restore from backup
# (Assuming you have a backup)
cp /backup/bin/main ./bin/main

# Start
./bin/main > /tmp/backend.log 2>&1 &
```

### Rollback Frontend
```bash
# Kill Next.js
pkill -f "next"

# Restore previous version
git checkout HEAD~1 -- components/app/api
npm run build
npm run dev
```

## Monitoring & Health Checks (Ongoing)

### Daily Checks
```bash
# Backend is running
ps aux | grep "bin/main" | grep -v grep

# Backend health
curl http://localhost:8081/api/accessibility/health

# Frontend is running
ps aux | grep "next" | grep -v grep

# Frontend health via proxy
curl http://localhost:3000/api/accessibility/health

# Backend logs for errors
tail -50 /tmp/backend.log | grep -i error
```

### Weekly Checks
- [ ] Test full speech-to-intent flow
- [ ] Check database size (embeddings growing?)
- [ ] Review API response times
- [ ] Check error rates in logs
- [ ] Verify all services are running
- [ ] Monitor API quotas (Google, Gemini)

### Monthly Checks
- [ ] Review performance metrics
- [ ] Test disaster recovery
- [ ] Update dependencies if needed
- [ ] Review security logs
- [ ] Plan capacity needs

## Metrics to Monitor

### Performance Metrics
| Metric | Target | Alert Threshold |
|--------|--------|-----------------|
| Transcription time | 2-5s | >10s |
| RAG search time | <500ms | >2s |
| LLM response time | 2-3s | >5s |
| Total latency | <10s | >15s |
| Error rate | <1% | >5% |

### System Metrics
| Metric | Target | Alert Threshold |
|--------|--------|-----------------|
| Backend uptime | 99.9% | <95% |
| Frontend uptime | 99.9% | <95% |
| DB connectivity | 100% | Any failure |
| API quota usage | <80% | >90% |
| Memory usage | <300MB | >500MB |

## Documentation

After deployment, ensure:
- [ ] Team has access to QUICK_REFERENCE.md
- [ ] Team has access to TESTING_SPEECH_RAG.md
- [ ] Backend logs are being monitored
- [ ] Alert system is configured
- [ ] Runbook is documented

## Deployment Success Criteria

Deployment is **COMPLETE** when:

✅ Backend health check returns 200
✅ Frontend loads without errors
✅ API proxy routes work
✅ Transcription endpoint works
✅ Intent analysis endpoint works (when auth'd)
✅ RAG context appears in results
✅ No errors in browser console
✅ No errors in backend logs
✅ Performance is acceptable (<10 sec total)
✅ Error handling works gracefully

## Emergency Contacts

If deployment has critical issues:

1. **Check logs first**
   - Backend: `tail -100 /tmp/backend.log`
   - Frontend: Browser console (F12)

2. **Restart services**
   - Backend: `pkill -f bin/main && ./bin/main &`
   - Frontend: `pkill -f next && npm run dev &`

3. **Verify dependencies**
   - Google Cloud credentials
   - Gemini API key
   - PostgreSQL connection
   - Redis connection

4. **Verify permissions**
   - Microphone permission in browser
   - HTTPS requirement (localhost OK)
   - CORS configuration

5. **Check external services**
   - Google Cloud Speech API status
   - Gemini API status
   - PostgreSQL availability
   - Network connectivity

## Sign-Off

After successful deployment:

- [ ] Product Owner: Signs off on feature
- [ ] Backend Engineer: Confirms no errors
- [ ] Frontend Engineer: Confirms UI works
- [ ] QA: Completes test scenarios
- [ ] DevOps: Monitors health metrics
- [ ] Documentation: Updated and available

---

**Deployment Date**: _______________
**Deployed By**: _______________
**Verified By**: _______________
**Status**: ☐ Pending ☐ In Progress ☐ Complete ☐ Rolled Back

**Notes**: _______________________________________________________________

This checklist ensures smooth deployment of the speech-to-text RAG integration feature.

Last updated: After frontend RAG integration complete
