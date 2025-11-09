// Proxy for http://localhost:8080/schedule?room=<roomId>&from=<fromDate>&to=<toDate>
import { NextRequest, NextResponse } from 'next/server';

export async function GET(request: NextRequest) {
  const { searchParams } = new URL(request.url);
  const roomId = searchParams.get('room');
  const fromDate = searchParams.get('from');
  const toDate = searchParams.get('to');

  const apiUrl = `${process.env.BACKEND_URL}/schedule?room=${encodeURIComponent(roomId || '')}&from=${encodeURIComponent(fromDate || '')}&to=${encodeURIComponent(toDate || '')}`;

  const response = await fetch(apiUrl, {
    headers: {
        "Authorization": `Bearer ${process.env.BACKEND_SECRET}`,
    },
  });
  if (!response.ok) {
    return NextResponse.json({ error: 'Failed to fetch schedule' }, { status: response.status });
  }
  const data = await response.json();

  return NextResponse.json(data);
}