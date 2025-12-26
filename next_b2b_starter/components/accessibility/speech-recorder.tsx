'use client';

import { useState, useRef, useEffect } from 'react';
import { Button } from '@/components/ui/button';
import { Loader2, Mic, Square } from 'lucide-react';

export function SpeechRecorder() {
  const [isRecording, setIsRecording] = useState(false);
  const [isTranscribing, setIsTranscribing] = useState(false);
  const [transcript, setTranscript] = useState('');
  const [intents, setIntents] = useState<any[]>([]);
  const [error, setError] = useState('');
  const [browserSupported, setBrowserSupported] = useState(true);
  const [useRAG, setUseRAG] = useState(true);
  const [ragContext, setRagContext] = useState('');
  const [primaryIntent, setPrimaryIntent] = useState('');

  const mediaRecorderRef = useRef<MediaRecorder | null>(null);
  const audioChunksRef = useRef<Blob[]>([]);

  // Check browser support on mount - but don't cause hydration mismatch
  useEffect(() => {
    if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
      setBrowserSupported(false);
    }
  }, []);

  // Request microphone access and start recording
  const startRecording = async () => {
    try {
      setError('');

      // Check if mediaDevices is available
      if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
        setError(
          'Microphone access is not supported in your browser. Please use Chrome, Firefox, Safari, or Edge.'
        );
        return;
      }

      // Request microphone permission with specific constraints
      const stream = await navigator.mediaDevices.getUserMedia({
        audio: {
          echoCancellation: true,
          noiseSuppression: true,
          autoGainControl: true,
        },
      });

      const mediaRecorder = new MediaRecorder(stream, {
        mimeType: 'audio/webm',
      });

      audioChunksRef.current = [];

      mediaRecorder.ondataavailable = (event) => {
        audioChunksRef.current.push(event.data);
      };

      mediaRecorder.onstop = async () => {
        const audioBlob = new Blob(audioChunksRef.current, { type: 'audio/webm' });
        await transcribeAudio(audioBlob);
        stream.getTracks().forEach((track) => track.stop());
      };

      mediaRecorder.start();
      mediaRecorderRef.current = mediaRecorder;
      setIsRecording(true);
    } catch (err: any) {
      console.error('Microphone error:', err);

      // Provide specific error messages
      if (err.name === 'NotAllowedError') {
        setError(
          'Microphone permission denied. Please check your browser settings and allow microphone access for this site. You may need to refresh the page and try again.'
        );
      } else if (err.name === 'NotFoundError' || err.name === 'DevicesNotFoundError') {
        setError(
          'No microphone device found. Please check that your microphone is connected and working.'
        );
      } else if (err.name === 'NotReadableError' || err.name === 'SecurityError') {
        setError(
          'Unable to access microphone. Your microphone may be in use by another application or your browser may not have permission.'
        );
      } else {
        setError(`Microphone error: ${err.message || err.name || 'Unknown error'}`);
      }
    }
  };

  // Stop recording
  const stopRecording = () => {
    if (mediaRecorderRef.current && isRecording) {
      mediaRecorderRef.current.stop();
      setIsRecording(false);
    }
  };

  // Analyze intent with RAG
  const analyzeIntentWithRAG = async (transcribedText: string) => {
    try {
      const response = await fetch('/api/accessibility/analyze-intent', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        credentials: 'include', // Include cookies in the request
        body: JSON.stringify({
          transcript: transcribedText,
          use_rag: useRAG,
          max_documents: 3,
        }),
      });

      console.log('[Frontend] Intent analysis response status:', response.status);

      const text = await response.text();
      console.log('[Frontend] Intent analysis response:', text.substring(0, 500));

      let data;
      try {
        data = JSON.parse(text);
      } catch (parseError) {
        console.error('[Frontend] Failed to parse intent analysis JSON:', parseError);
        return;
      }

      if (!response.ok) {
        console.error('[Frontend] Intent analysis failed:', data.message);
        return;
      }

      // Update state with intent analysis results
      if (data.data) {
        setPrimaryIntent(data.data.primary_intent || '');
        setIntents(data.data.suggested_intents || []);
        setRagContext(data.data.rag_context || '');
      }
    } catch (err: any) {
      console.error('[Frontend] Intent analysis error:', err);
      // Don't show error to user - this is an enhancement, transcription already succeeded
    }
  };

  // Send audio to transcription API
  const transcribeAudio = async (audioBlob: Blob) => {
    try {
      setIsTranscribing(true);
      setTranscript('');
      setIntents([]);
      setPrimaryIntent('');
      setRagContext('');

      // Convert blob to base64
      const reader = new FileReader();
      reader.onload = async () => {
        const base64Audio = (reader.result as string).split(',')[1];

        try {
          // Call transcription API
          const response = await fetch('/api/accessibility/transcribe', {
            method: 'POST',
            headers: {
              'Content-Type': 'application/json',
            },
            credentials: 'include', // Include cookies in the request
            body: JSON.stringify({
              audio_base64: base64Audio,
              audio_mime_type: 'audio/webm',
              language: 'en-US',
            }),
          });

          console.log('[Frontend] Response status:', response.status);
          console.log('[Frontend] Response headers:', response.headers);

          // First try to get text to debug
          const text = await response.text();
          console.log('[Frontend] Response text:', text.substring(0, 500));

          // Then try to parse as JSON
          let data;
          try {
            data = JSON.parse(text);
          } catch (parseError) {
            console.error('[Frontend] Failed to parse JSON:', parseError);
            setError(
              `Invalid response format from server. Response: ${text.substring(
                0,
                200
              )}`
            );
            setIsTranscribing(false);
            return;
          }

          if (!response.ok) {
            setError(data.message || `Request failed with status ${response.status}`);
            setIsTranscribing(false);
            return;
          }

          const transcribedText = data.data?.transcript || '';
          setTranscript(transcribedText);
          setIntents(data.data?.intents || []);

          // Analyze intent with RAG if we have a transcript
          if (transcribedText && useRAG) {
            await analyzeIntentWithRAG(transcribedText);
          }
        } catch (fetchError: any) {
          console.error('[Frontend] Fetch error:', fetchError);
          setError(`Network error: ${fetchError.message}`);
        } finally {
          setIsTranscribing(false);
        }
      };

      reader.readAsDataURL(audioBlob);
    } catch (err: any) {
      console.error('[Frontend] Transcription error:', err);
      setError(`Transcription error: ${err.message}`);
      setIsTranscribing(false);
    }
  };

  // Prevent hydration mismatch by ensuring consistent render
  // All conditional sections must render on both server and client initially,
  // with visibility controlled by CSS or actual DOM presence
  return (
    <div className="w-full max-w-2xl mx-auto p-6 bg-white rounded-lg shadow-lg">
      <h2 className="text-2xl font-bold mb-6">Speech to Text</h2>

      {/* Browser Support Check - Always in DOM but hidden if supported */}
      <div
        className={`mb-6 p-4 bg-yellow-50 border border-yellow-200 rounded text-yellow-900 ${
          browserSupported ? 'hidden' : ''
        }`}
      >
        <p className="font-semibold mb-2">⚠️ Browser Not Supported</p>
        <p>
          Your browser does not support microphone access. Please use Chrome, Firefox,
          Safari, or Edge.
        </p>
      </div>

      {/* Recording Controls */}
      <div className="flex gap-3 mb-6">
        {!isRecording ? (
          <Button
            onClick={startRecording}
            disabled={isTranscribing || !browserSupported}
            className="flex items-center gap-2"
          >
            <Mic className="w-4 h-4" />
            Start Recording
          </Button>
        ) : (
          <Button
            onClick={stopRecording}
            className="flex items-center gap-2 bg-red-600 hover:bg-red-700"
          >
            <Square className="w-4 h-4" />
            Stop Recording
          </Button>
        )}

        {isTranscribing && (
          <div className="flex items-center gap-2 text-blue-600">
            <Loader2 className="w-4 h-4 animate-spin" />
            <span>Transcribing...</span>
          </div>
        )}
      </div>

      {/* RAG Options */}
      <div className="mb-6 p-4 bg-gray-50 rounded border border-gray-200">
        <label className="flex items-center gap-2 cursor-pointer">
          <input
            type="checkbox"
            checked={useRAG}
            onChange={(e) => setUseRAG(e.target.checked)}
            className="w-4 h-4 rounded"
          />
          <span className="text-sm font-medium text-gray-700">
            Use Knowledge Base (RAG) for better understanding
          </span>
        </label>
        <p className="text-xs text-gray-600 mt-2">
          When enabled, your message will be matched against relevant documents to provide better intent analysis.
        </p>
      </div>

      {/* Error Display */}
      {error && (
        <div className="mb-6 p-4 bg-red-50 border border-red-200 rounded text-red-700 text-sm">
          <p className="font-semibold mb-2">⚠️ {error.split(':')[0]}</p>
          <p className="mb-3">{error}</p>
          <details className="text-xs">
            <summary className="cursor-pointer font-semibold mb-2">
              How to fix microphone permission issues:
            </summary>
            <ul className="list-disc list-inside space-y-1 mt-2">
              <li>
                <strong>Chrome:</strong> Click the lock icon in the address bar →
                Site settings → Microphone → Allow
              </li>
              <li>
                <strong>Firefox:</strong> Preferences → Privacy → Permissions →
                Microphone → Allow
              </li>
              <li>
                <strong>Safari:</strong> System Preferences → Security & Privacy
                → Microphone → Check this app
              </li>
              <li>Reset by removing the site from permissions and trying again</li>
              <li>Ensure your microphone is not in use by another application</li>
              <li>Check that your microphone device is physically connected</li>
            </ul>
          </details>
        </div>
      )}

      {/* Transcript Display */}
      {transcript && (
        <div className="mb-6">
          <h3 className="text-lg font-semibold mb-2">Transcript</h3>
          <div className="p-4 bg-gray-50 rounded border border-gray-200">
            <p className="text-gray-800">{transcript}</p>
          </div>
        </div>
      )}

      {/* Primary Intent */}
      {primaryIntent && (
        <div className="mb-6">
          <h3 className="text-lg font-semibold mb-2">Primary Intent (with RAG Context)</h3>
          <div className="p-4 bg-green-50 rounded border border-green-200">
            <p className="text-green-900 font-medium">{primaryIntent}</p>
          </div>
        </div>
      )}

      {/* Suggested Intents Display */}
      {intents.length > 0 && (
        <div className="mb-6">
          <h3 className="text-lg font-semibold mb-2">Suggested Intents</h3>
          <div className="space-y-2">
            {intents.map((intent, idx) => (
              <div
                key={idx}
                className="p-3 bg-blue-50 border border-blue-200 rounded hover:bg-blue-100 cursor-pointer"
              >
                <div className="font-medium text-blue-900">{intent.intent}</div>
                {intent.confidence && (
                  <div className="text-sm text-blue-700">
                    Confidence: {(intent.confidence * 100).toFixed(0)}%
                  </div>
                )}
              </div>
            ))}
          </div>
        </div>
      )}

      {/* RAG Context Display */}
      {ragContext && (
        <div className="mb-6">
          <h3 className="text-lg font-semibold mb-2">Knowledge Base Context Used</h3>
          <div className="p-4 bg-purple-50 rounded border border-purple-200">
            <p className="text-purple-900 text-sm whitespace-pre-wrap">{ragContext}</p>
          </div>
        </div>
      )}

      {/* Instructions - Always in DOM, hidden when transcript exists */}
      <div
        className={`p-4 bg-blue-50 border border-blue-200 rounded text-sm text-blue-900 ${
          transcript ? 'hidden' : ''
        }`}
      >
        <p className="font-semibold mb-2">How to use:</p>
        <ol className="list-decimal list-inside space-y-1">
          <li>Click "Start Recording" to begin</li>
          <li>Speak clearly into your microphone</li>
          <li>Click "Stop Recording" when done</li>
          <li>Your speech will be transcribed and analyzed for intent</li>
        </ol>
      </div>
    </div>
  );
}
