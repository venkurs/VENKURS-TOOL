import { NextResponse } from "next/server";

const API = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

export async function POST(req: Request) {
  const body = await req.json();
  const res = await fetch(`${API}/api/v1/investigations`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ title: "Web investigation", target: body.target }),
  });
  const data = await res.json();
  return NextResponse.json(data);
}
