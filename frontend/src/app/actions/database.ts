"use server";

import { cookies } from "next/headers";
import type {
  DatabaseOverview,
  DatabaseTableRows,
} from "@/lib/types/database";

const GOLANG_BASE = process.env.BACKEND_API_URL || "http://localhost:8080/api";

async function getHeaders() {
  const cookieStore = await cookies();
  const token = cookieStore.get("token")?.value;
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
  };
  if (token) {
    headers["Authorization"] = `Bearer ${token}`;
  }
  return headers;
}

export async function getDatabaseOverviewAction() {
  try {
    const headers = await getHeaders();
    const res = await fetch(`${GOLANG_BASE}/admin/database/tables`, {
      method: "GET",
      headers,
      cache: "no-store",
    });
    const data = await res.json();
    if (!res.ok) {
      return { status: "error" as const, message: data.error || "Gagal memuat metadata database." };
    }
    return { status: "success" as const, data: data as DatabaseOverview };
  } catch (err) {
    console.error("getDatabaseOverviewAction Error:", err);
    return { status: "error" as const, message: "Gagal terhubung ke server backend Go." };
  }
}

export async function getDatabaseTableRowsAction(
  table: string,
  page = 1,
  limit = 50,
  mask = true,
) {
  try {
    const headers = await getHeaders();
    const params = new URLSearchParams({
      page: String(page),
      limit: String(limit),
      mask: mask ? "1" : "0",
    });
    const res = await fetch(
      `${GOLANG_BASE}/admin/database/tables/${encodeURIComponent(table)}?${params.toString()}`,
      { method: "GET", headers, cache: "no-store" },
    );
    const data = await res.json();
    if (!res.ok) {
      return { status: "error" as const, message: data.error || "Gagal memuat data tabel." };
    }
    return { status: "success" as const, data: data as DatabaseTableRows };
  } catch (err) {
    console.error("getDatabaseTableRowsAction Error:", err);
    return { status: "error" as const, message: "Gagal terhubung ke server backend Go." };
  }
}
