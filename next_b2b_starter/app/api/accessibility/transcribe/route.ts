import { NextRequest, NextResponse } from 'next/server';
import { cookies } from 'next/headers';
import { SESSION_JWT_COOKIE_NAME } from '@/lib/auth/constants';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8081/api';

export async function POST(request: NextRequest) {
  try {
    const body = await request.json();

    // Forward the request to the Go backend
    // Note: API_BASE_URL already includes /api, so we just add the endpoint path
    const url = `${API_BASE_URL}/accessibility/transcribe`;
    console.log('[Transcribe] Proxying to:', url);

    // Get JWT token from cookies using Next.js cookies() function (server-side)
    const cookieStore = await cookies();
    
    // Debug: Log all available cookies
    const allCookies = cookieStore.getAll();
    console.log('[Transcribe] All available cookies:', allCookies.map(c => c.name).join(', '));
    
    const jwtToken = cookieStore.get(SESSION_JWT_COOKIE_NAME)?.value;
    
    console.log('[Transcribe] SESSION_JWT_COOKIE_NAME:', SESSION_JWT_COOKIE_NAME);
    console.log('[Transcribe] JWT token extracted:', jwtToken ? 'Found' : 'Not found');
    if (jwtToken) {
      console.log('[Transcribe] JWT token preview:', jwtToken.substring(0, 20) + '...');
    }

    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
    };

    // Forward JWT token if available (enables RAG for authenticated users)
    if (jwtToken) {
      headers['Authorization'] = `Bearer ${jwtToken}`;
      console.log('[Transcribe] Forwarding JWT token to backend');
    } else {
      console.log('[Transcribe] No JWT token found - request will be unauthenticated');
    }

    const response = await fetch(url, {
      method: 'POST',
      headers,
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
