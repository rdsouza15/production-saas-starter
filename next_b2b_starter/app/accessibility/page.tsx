import { SpeechRecorder } from '@/components/accessibility/speech-recorder';

export const metadata = {
  title: 'Speech to Text - Accessibility',
  description: 'Convert speech to text for accessibility',
};

export default function AccessibilityPage() {
  return (
    <main className="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100 py-12 px-4">
      <div className="max-w-4xl mx-auto">
        <div className="mb-8">
          <h1 className="text-4xl font-bold text-gray-900 mb-2">
            Accessibility Features
          </h1>
          <p className="text-lg text-gray-600">
            Tools to help users communicate effectively
          </p>
        </div>

        <div className="bg-white rounded-lg shadow-lg p-8 mb-8">
          <div className="grid md:grid-cols-2 gap-8">
            <div>
              <h2 className="text-2xl font-bold text-gray-900 mb-4">
                Speech to Text
              </h2>
              <p className="text-gray-600 mb-4">
                Convert your speech to text using AI-powered speech recognition.
                Perfect for users with speech impairments or those who prefer verbal input.
              </p>
              <ul className="space-y-2 text-gray-600">
                <li className="flex items-start">
                  <span className="mr-3">✓</span>
                  <span>Real-time speech recognition</span>
                </li>
                <li className="flex items-start">
                  <span className="mr-3">✓</span>
                  <span>Automatic intent analysis</span>
                </li>
                <li className="flex items-start">
                  <span className="mr-3">✓</span>
                  <span>Works offline and online</span>
                </li>
                <li className="flex items-start">
                  <span className="mr-3">✓</span>
                  <span>Privacy-focused design</span>
                </li>
              </ul>
            </div>

            <SpeechRecorder />
          </div>
        </div>

        <div className="bg-blue-50 border border-blue-200 rounded-lg p-6">
          <h3 className="text-lg font-semibold text-blue-900 mb-2">
            📝 About Speech-to-Text
          </h3>
          <p className="text-blue-800">
            This feature helps users with aphasia, dysarthria, or other speech
            impairments communicate more effectively. The system converts spoken
            words into text and suggests actions based on the content.
          </p>
        </div>
      </div>
    </main>
  );
}
