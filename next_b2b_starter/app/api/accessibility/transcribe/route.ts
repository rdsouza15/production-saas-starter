import { NextRequest, NextResponse } from 'next/server';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8081/api';

export async function POST(request: NextRequest) {
  try {
    const body = await request.json();

    // Forward the request to the Go backend
    // Note: API_BASE_URL already includes /api, so we just add the endpoint path
    const url = `${API_BASE_URL}/accessibility/transcribe`;
    console.log('[Transcribe] Proxying to:', url);

    const response = await fetch(url, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(body),
    });

    const text = await response.text();
    console.log('[Transcribe] Backend response status:', response.status);
    console.log('[Transcribe] Backend response body:', text.substring(0, 500));

    // Try to parse as JSON
    let data;
    try {
      data = JSON.parse(text);
    } catch (e) {
      console.error('[Transcribe] Failed to parse response as JSON:', text);
      return NextResponse.json(
        {
          code: 'error',
          message: `Invalid response from backend: ${text.substring(0, 100)}`,
        },
        { status: 500 }
      );
    }

    return NextResponse.json(data, { status: response.status });
  } catch (error: any) {
    console.error('[Transcribe] Proxy error:', error);
    return NextResponse.json(
      {
        code: 'error',
        message: error.message || 'Failed to transcribe audio',
      },
      { status: 500 }
    );
  }
}
