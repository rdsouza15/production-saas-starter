import { NextRequest, NextResponse } from 'next/server';
import { cookies } from 'next/headers';
import { SESSION_JWT_COOKIE_NAME } from '@/lib/auth/constants';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8081/api';

export async function POST(request: NextRequest) {
  try {
    const body = await request.json();

    // Get JWT token from cookies using Next.js cookies() function (server-side)
    const cookieStore = await cookies();
    
    // Debug: Log all available cookies
    const allCookies = cookieStore.getAll();
    console.log('[AnalyzeIntent] All available cookies:', allCookies.map(c => c.name).join(', '));
    
    const jwtToken = cookieStore.get(SESSION_JWT_COOKIE_NAME)?.value;
    
    console.log('[AnalyzeIntent] JWT token extracted:', jwtToken ? 'Found' : 'Not found');
    if (jwtToken) {
      console.log('[AnalyzeIntent] JWT token preview:', jwtToken.substring(0, 20) + '...');
    }

    // Get auth headers from the request if needed
    const headers: any = {
      'Content-Type': 'application/json',
    };

    // Forward JWT token if available
    if (jwtToken) {
      headers['Authorization'] = `Bearer ${jwtToken}`;
      console.log('[AnalyzeIntent] Forwarding JWT token to backend');
    } else {
      console.log('[AnalyzeIntent] No JWT token found - request will be unauthenticated');
    }

    // Forward the request to the Go backend
    // Note: API_BASE_URL already includes /api, so we just add the endpoint path
    const url = `${API_BASE_URL}/accessibility/analyze-intent`;
    console.log('[AnalyzeIntent] Proxying to:', url);

    const response = await fetch(url, {
      method: 'POST',
      headers,
      body: JSON.stringify(body),
    });

    const text = await response.text();
    console.log('[AnalyzeIntent] Backend response status:', response.status);

    // Try to parse as JSON
    let data;
    try {
      data = JSON.parse(text);
    } catch (e) {
      console.error('[AnalyzeIntent] Failed to parse response as JSON:', text);
      return NextResponse.json(
        {
          code: 'error',
          message: `Invalid response from backend`,
        },
        { status: 500 }
      );
    }

    return NextResponse.json(data, { status: response.status });
  } catch (error: any) {
    console.error('[AnalyzeIntent] Proxy error:', error);
    return NextResponse.json(
      {
        code: 'error',
        message: error.message || 'Failed to analyze intent',
      },
      { status: 500 }
    );
  }
}
