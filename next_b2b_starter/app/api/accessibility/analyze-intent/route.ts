import { NextRequest, NextResponse } from 'next/server';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8081/api';

export async function POST(request: NextRequest) {
  try {
    const body = await request.json();

    // Get auth headers from the request if needed
    const headers: any = {
      'Content-Type': 'application/json',
    };

    // Forward any auth headers from the original request
    const authHeader = request.headers.get('authorization');
    if (authHeader) {
      headers['Authorization'] = authHeader;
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
