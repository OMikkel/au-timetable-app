// Proxy for http://localhost:8080/rooms?search=<roomId>
import { NextRequest, NextResponse } from 'next/server';

export async function GET(request: NextRequest) {
    const { searchParams } = new URL(request.url);
    const search = searchParams.get('search');

    const apiUrl = `${process.env.BACKEND_URL}/rooms?search=${encodeURIComponent(search || '')}`;

    const response = await fetch(apiUrl);
    if (!response.ok) {
        return NextResponse.json({ error: 'Failed to fetch rooms' }, { status: response.status });
    }
    const data = await response.json();

    return NextResponse.json(data);
}