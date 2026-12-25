"use client";

import React, { useCallback, useEffect, useMemo, useState } from "react";
import {
  Database,
  Download,
  Search,
  Table2,
  Columns3,
  Rows3,
  Link2,
  KeyRound,
  FileSpreadsheet,
  ShieldCheck,
  ChevronLeft,
  ChevronRight,
  RefreshCw,
  AlertCircle,
  Eye,
  EyeOff,
} from "lucide-react";
import { toast } from "react-toastify";
import {
  getDatabaseOverviewAction,
  getDatabaseTableRowsAction,
} from "@/app/actions/database";
import type {
  DatabaseColumn,
  DatabaseOverview,
  DatabaseTable,
  DatabaseTableRows,
} from "@/lib/types/database";

const numberFormat = new Intl.NumberFormat("id-ID");

function formatValue(value: unknown): string {
  if (value === null || value === undefined) return "NULL";
  return String(value);
}

function ExportButton({
  table,
  mask,
  label,
  primary = false,
}: {
  table?: string;
  mask: boolean;
  label: string;
  primary?: boolean;
}) {
  const params = new URLSearchParams({ mask: mask ? "1" : "0" });
  if (table) params.set("table", table);
  const href = `/api/backend/admin/database/export?${params.toString()}`;

  return (
    <a
      href={href}
      download
      className={`inline-flex items-center gap-2 rounded-xl px-4 py-2.5 text-sm font-semibold transition-colors ${
        primary
          ? "bg-[#3c39d6] text-white hover:bg-[#2f2cb8]"
          : "border border-zinc-200 bg-white text-zinc-900 hover:bg-zinc-50"
      }`}
    >
      <FileSpreadsheet className="w-4 h-4" />
      {label}
    </a>
  );
}

export default function DatabaseBrowserPage() {
  const [overview, setOverview] = useState<DatabaseOverview | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [selectedTable, setSelectedTable] = useState<string | null>(null);
  const [search, setSearch] = useState("");
  const [activeTab, setActiveTab] = useState<"columns" | "data">("columns");
  const [rowsData, setRowsData] = useState<DatabaseTableRows | null>(null);
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(50);
  const [mask, setMask] = useState(true);
  const [busy, setBusy] = useState(false);

  const loadOverview = useCallback(async () => {
    const res = await getDatabaseOverviewAction();
    if (res.status === "error") {
      setError(res.message);
      return;
    }
    setError(null);
    setOverview(res.data);
    setSelectedTable((prev) =>
      prev && res.data.tables.some((t) => t.name === prev)
        ? prev
        : res.data.tables[0]?.name ?? null,
    );
  }, []);

  useEffect(() => {
    loadOverview();
  }, [loadOverview]);

  const currentTable: DatabaseTable | null = useMemo(() => {
    if (!overview || !selectedTable) return null;
    return overview.tables.find((t) => t.name === selectedTable) ?? null;
  }, [overview, selectedTable]);

  const loadRows = useCallback(async () => {
    if (!selectedTable) return;
    setBusy(true);
    const res = await getDatabaseTableRowsAction(selectedTable, page, limit, mask);
    setBusy(false);
    if (res.status === "error") {
      toast.error(res.message);
      return;
    }
    setRowsData(res.data);
  }, [selectedTable, page, limit, mask]);

  useEffect(() => {
    if (activeTab === "data") {
      loadRows();
    }
  }, [activeTab, loadRows]);

  const filteredTables = useMemo(() => {
    if (!overview) return [];
    const q = search.trim().toLowerCase();
    if (!q) return overview.tables;
    return overview.tables.filter((t) => t.name.toLowerCase().includes(q));
  }, [overview, search]);

  const totalPages = rowsData
    ? Math.max(1, Math.ceil(rowsData.total / rowsData.limit))
    : 1;

  const handleSelectTable = (name: string) => {
    setSelectedTable(name);
    setPage(1);
    setRowsData(null);
  };

  return (
    <div className="flex flex-col gap-6 text-zinc-900">
      {/* Header */}
      <div className="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
        <div className="flex items-start gap-3">
          <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl bg-[#030037] text-white">
            <Database className="w-5 h-5" />
          </div>
          <div>
            <h1 className="text-2xl font-bold tracking-tight text-zinc-900">
              Browser Database
            </h1>
            <p className="text-sm text-zinc-600 mt-0.5">
              {overview
                ? `PostgreSQL · ${overview.database} · ${overview.total_tables} tabel · ${overview.total_columns} kolom · ${numberFormat.format(overview.total_rows)} baris`
                : "Skema tabel, tipe kolom, relasi, dan ekspor seluruh data"}
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <label className="inline-flex cursor-pointer items-center gap-2 rounded-xl border border-zinc-200 bg-white px-3 py-2.5 text-sm font-medium text-zinc-900 select-none">
            <input
              type="checkbox"
              checked={!mask}
              onChange={(e) => {
                setMask(!e.target.checked);
                if (activeTab === "data") setPage(1);
              }}
              className="h-4 w-4 accent-[#3c39d6]"
            />
            {mask ? <EyeOff className="w-4 h-4 text-zinc-700" /> : <Eye className="w-4 h-4 text-zinc-700" />}
            <span className="text-zinc-900">Data sensitif mentah</span>
          </label>

          <button
            type="button"
            onClick={loadOverview}
            className="inline-flex items-center gap-2 rounded-xl border border-zinc-200 bg-white px-3 py-2.5 text-sm font-medium text-zinc-900 hover:bg-zinc-50"
            title="Muat ulang metadata"
          >
            <RefreshCw className="w-4 h-4" />
          </button>

          <ExportButton mask={mask} label="Unduh Excel Semua Tabel" primary />
        </div>
      </div>

      {error && (
        <div className="flex items-center gap-3 rounded-2xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">
          <AlertCircle className="w-5 h-5 shrink-0" />
          <span>{error}</span>
          <button
            type="button"
            onClick={loadOverview}
            className="ml-auto font-semibold underline text-red-900"
          >
            Coba lagi
          </button>
        </div>
      )}

      {/* Ringkasan */}
      <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <div className="rounded-2xl border border-zinc-100 bg-white p-4 shadow-sm">
          <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-zinc-600">
            <Table2 className="w-4 h-4 text-[#3c39d6]" /> Total Tabel
          </div>
          <p className="mt-2 text-2xl font-bold text-zinc-900">
            {overview ? overview.total_tables : "—"}
          </p>
        </div>
        <div className="rounded-2xl border border-zinc-100 bg-white p-4 shadow-sm">
          <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-zinc-600">
            <Columns3 className="w-4 h-4 text-[#3c39d6]" /> Total Kolom
          </div>
          <p className="mt-2 text-2xl font-bold text-zinc-900">
            {overview ? overview.total_columns : "—"}
          </p>
        </div>
        <div className="rounded-2xl border border-zinc-100 bg-white p-4 shadow-sm">
          <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-zinc-600">
            <Rows3 className="w-4 h-4 text-[#3c39d6]" /> Total Baris
          </div>
          <p className="mt-2 text-2xl font-bold text-zinc-900">
            {overview ? numberFormat.format(overview.total_rows) : "—"}
          </p>
        </div>
        <div className="rounded-2xl border border-zinc-100 bg-white p-4 shadow-sm">
          <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-zinc-600">
            <Link2 className="w-4 h-4 text-[#3c39d6]" /> Relasi Foreign Key
          </div>
          <p className="mt-2 text-2xl font-bold text-zinc-900">
            {overview ? overview.relations.length : "—"}
          </p>
        </div>
      </div>

      {/* Konten utama */}
      <div className="grid gap-5 lg:grid-cols-[280px_minmax(0,1fr)]">
        {/* Daftar tabel */}
        <div className="rounded-2xl border border-zinc-100 bg-white shadow-sm flex flex-col overflow-hidden">
          <div className="p-4 border-b border-zinc-100">
            <label className="block text-xs font-semibold uppercase tracking-wide text-zinc-700 mb-2">
              Cari Tabel
            </label>
            <div className="relative">
              <Search className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-zinc-500" />
              <input
                type="text"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                placeholder="Nama tabel..."
                className="w-full rounded-xl border border-zinc-200 bg-white pl-9 pr-3 py-2 text-sm text-black placeholder:text-zinc-500 focus:border-[#3c39d6] focus:outline-none"
              />
            </div>
          </div>
          <div className="max-h-[640px] overflow-y-auto p-2 flex flex-col gap-1">
            {filteredTables.length === 0 && (
              <p className="px-3 py-6 text-center text-sm text-zinc-600">
                {overview ? "Tidak ada tabel cocok." : "Memuat daftar tabel..."}
              </p>
            )}
            {filteredTables.map((tbl) => {
              const active = tbl.name === selectedTable;
              return (
                <button
                  key={tbl.name}
                  type="button"
                  onClick={() => handleSelectTable(tbl.name)}
                  className={`w-full text-left rounded-xl px-3 py-2.5 transition-colors ${
                    active
                      ? "bg-[#030037] text-white"
                      : "text-zinc-900 hover:bg-zinc-100"
                  }`}
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-semibold text-sm truncate">{tbl.name}</span>
                    <span
                      className={`text-[11px] font-medium shrink-0 ${
                        active ? "text-white/70" : "text-zinc-600"
                      }`}
                    >
                      {numberFormat.format(tbl.row_count)} baris
                    </span>
                  </div>
                  <div
                    className={`text-[11px] mt-0.5 ${
                      active ? "text-white/60" : "text-zinc-500"
                    }`}
                  >
                    {tbl.column_count} kolom
                  </div>
                </button>
              );
            })}
          </div>
        </div>

        {/* Detail tabel */}
        <div className="rounded-2xl border border-zinc-100 bg-white shadow-sm overflow-hidden min-w-0">
          {currentTable ? (
            <>
              <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between border-b border-zinc-100 px-5 py-4">
                <div className="min-w-0">
                  <div className="flex items-center gap-2">
                    <Table2 className="w-5 h-5 text-[#3c39d6] shrink-0" />
                    <h2 className="text-lg font-bold text-zinc-900 truncate">
                      {currentTable.name}
                    </h2>
                  </div>
                  <p className="text-xs text-zinc-600 mt-0.5">
                    {currentTable.column_count} kolom · {numberFormat.format(currentTable.row_count)} baris
                    {mask && " · data sensitif di-mask"}
                  </p>
                </div>
                <ExportButton
                  table={currentTable.name}
                  mask={mask}
                  label="Excel Tabel Ini"
                />
              </div>

              {/* Tab */}
              <div className="flex gap-1 border-b border-zinc-100 px-5 pt-3">
                <button
                  type="button"
                  onClick={() => setActiveTab("columns")}
                  className={`px-4 py-2 text-sm font-semibold rounded-t-xl border-b-2 transition-colors ${
                    activeTab === "columns"
                      ? "border-[#3c39d6] text-[#3c39d6]"
                      : "border-transparent text-zinc-600 hover:text-zinc-900"
                  }`}
                >
                  Kolom &amp; Tipe
                </button>
                <button
                  type="button"
                  onClick={() => setActiveTab("data")}
                  className={`px-4 py-2 text-sm font-semibold rounded-t-xl border-b-2 transition-colors ${
                    activeTab === "data"
                      ? "border-[#3c39d6] text-[#3c39d6]"
                      : "border-transparent text-zinc-600 hover:text-zinc-900"
                  }`}
                >
                  Data ({numberFormat.format(currentTable.row_count)})
                </button>
              </div>

              {activeTab === "columns" && (
                <div className="overflow-x-auto">
                  <table className="w-full text-left text-sm">
                    <thead className="bg-zinc-50 text-xs uppercase tracking-wide text-zinc-700">
                      <tr>
                        <th className="px-4 py-3 font-semibold w-10">#</th>
                        <th className="px-4 py-3 font-semibold">Nama Kolom</th>
                        <th className="px-4 py-3 font-semibold">Tipe Data</th>
                        <th className="px-4 py-3 font-semibold">Nullable</th>
                        <th className="px-4 py-3 font-semibold">Kunci / Relasi</th>
                        <th className="px-4 py-3 font-semibold">Default</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-zinc-100">
                      {currentTable.columns.map((col: DatabaseColumn, i: number) => (
                        <tr key={col.name} className="hover:bg-zinc-50/70">
                          <td className="px-4 py-2.5 text-zinc-500 text-xs">{i + 1}</td>
                          <td className="px-4 py-2.5 font-semibold text-zinc-900">
                            {col.name}
                            {col.sensitive && (
                              <span className="ml-2 inline-flex items-center gap-1 rounded-md bg-amber-50 px-1.5 py-0.5 text-[10px] font-medium text-amber-800">
                                <ShieldCheck className="w-3 h-3" /> sensitif
                              </span>
                            )}
                          </td>
                          <td className="px-4 py-2.5">
                            <code className="rounded-md bg-indigo-50 px-2 py-0.5 text-xs font-semibold text-indigo-800">
                              {col.data_type}
                            </code>
                          </td>
                          <td className="px-4 py-2.5 text-zinc-700">
                            {col.is_nullable ? "YES" : "NOT NULL"}
                          </td>
                          <td className="px-4 py-2.5">
                            <div className="flex flex-wrap gap-1.5">
                              {col.is_primary_key && (
                                <span className="inline-flex items-center gap-1 rounded-md bg-[#030037] px-2 py-0.5 text-[11px] font-semibold text-white">
                                  <KeyRound className="w-3 h-3" /> PK
                                </span>
                              )}
                              {col.foreign_table && (
                                <button
                                  type="button"
                                  onClick={() => handleSelectTable(col.foreign_table!)}
                                  className="inline-flex items-center gap-1 rounded-md bg-blue-50 px-2 py-0.5 text-[11px] font-semibold text-blue-800 hover:bg-blue-100"
                                >
                                  <Link2 className="w-3 h-3" /> → {col.foreign_table}.{col.foreign_column}
                                </button>
                              )}
                              {!col.is_primary_key && !col.foreign_table && (
                                <span className="text-zinc-400">—</span>
                              )}
                            </div>
                          </td>
                          <td className="px-4 py-2.5 font-mono text-xs text-zinc-600 max-w-[200px] truncate" title={col.default}>
                            {col.default || "—"}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}

              {activeTab === "data" && (
                <>
                  <div className="overflow-x-auto">
                    {rowsData && rowsData.rows.length > 0 ? (
                      <table className="w-full text-left text-xs">
                        <thead className="bg-zinc-50 text-zinc-800">
                          <tr>
                            <th className="px-3 py-2.5 font-semibold text-zinc-600">#</th>
                            {rowsData.columns.map((col) => (
                              <th key={col.name} className="px-3 py-2.5 font-semibold whitespace-nowrap">
                                <div className="text-zinc-900">{col.name}</div>
                                <div className="text-[10px] font-normal text-zinc-500">
                                  {col.data_type}
                                  {col.foreign_table ? ` → ${col.foreign_table}` : ""}
                                </div>
                              </th>
                            ))}
                          </tr>
                        </thead>
                        <tbody className="divide-y divide-zinc-100">
                          {rowsData.rows.map((row, rIdx) => (
                            <tr key={rIdx} className="hover:bg-zinc-50/70">
                              <td className="px-3 py-2 text-zinc-500">
                                {(rowsData.page - 1) * rowsData.limit + rIdx + 1}
                              </td>
                              {row.map((cell, cIdx) => (
                                <td
                                  key={cIdx}
                                  className="px-3 py-2 text-zinc-900 max-w-[240px] truncate"
                                  title={formatValue(cell)}
                                >
                                  {cell === null || cell === undefined ? (
                                    <span className="italic text-zinc-400">NULL</span>
                                  ) : (
                                    formatValue(cell)
                                  )}
                                </td>
                              ))}
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    ) : (
                      <p className="px-5 py-10 text-center text-sm text-zinc-600">
                        {busy ? "Memuat baris..." : "Tabel ini tidak memiliki data."}
                      </p>
                    )}
                  </div>

                  {/* Pagination */}
                  <div className="flex flex-wrap items-center justify-between gap-3 border-t border-zinc-100 px-5 py-3 text-sm text-zinc-700">
                    <div className="flex items-center gap-2">
                      <label htmlFor="db-row-limit" className="text-zinc-700">
                        Baris per halaman
                      </label>
                      <select
                        id="db-row-limit"
                        value={limit}
                        onChange={(e) => {
                          setLimit(Number(e.target.value));
                          setPage(1);
                        }}
                        className="rounded-lg border border-zinc-200 bg-white px-2 py-1 text-sm text-black focus:border-[#3c39d6] focus:outline-none"
                      >
                        <option value={25}>25</option>
                        <option value={50}>50</option>
                        <option value={100}>100</option>
                        <option value={250}>250</option>
                      </select>
                    </div>
                    <div className="flex items-center gap-3">
                      <span>
                        Halaman {page} dari {totalPages} · total{" "}
                        {numberFormat.format(rowsData?.total ?? 0)} baris
                      </span>
                      <button
                        type="button"
                        disabled={page <= 1 || busy}
                        onClick={() => setPage((p) => Math.max(1, p - 1))}
                        className="rounded-lg border border-zinc-200 p-1.5 text-zinc-900 hover:bg-zinc-50 disabled:opacity-40"
                      >
                        <ChevronLeft className="w-4 h-4" />
                      </button>
                      <button
                        type="button"
                        disabled={page >= totalPages || busy}
                        onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
                        className="rounded-lg border border-zinc-200 p-1.5 text-zinc-900 hover:bg-zinc-50 disabled:opacity-40"
                      >
                        <ChevronRight className="w-4 h-4" />
                      </button>
                    </div>
                  </div>
                </>
              )}
            </>
          ) : (
            <div className="px-5 py-16 text-center text-sm text-zinc-600">
              {error ? "Tidak ada data yang dapat ditampilkan." : "Pilih tabel di sebelah kiri."}
            </div>
          )}
        </div>
      </div>

      {/* Petunjuk Excel */}
      <div className="rounded-2xl border border-zinc-100 bg-white p-5 shadow-sm">
        <div className="flex items-center gap-2 font-semibold text-zinc-900">
          <Download className="w-4 h-4 text-[#3c39d6]" />
          Tentang file Excel
        </div>
        <p className="mt-2 text-sm leading-relaxed text-zinc-700">
          Satu file <strong>.xlsx</strong> berisi sheet <strong>Ringkasan</strong>, sheet{" "}
          <strong>Relasi</strong> (daftar foreign key), dan satu sheet untuk setiap tabel.
          Baris pertama berisi nama kolom, baris kedua berisi tipe data + batasan
          (NOT NULL / PK / FK), lalu seluruh data tabel. Header kolom foreign key dan
          tautan di Ringkasan/Relasi terhubung langsung ke sheet tabel tujuan lewat
          hyperlink internal. Secara default kolom sensitif di-mask; aktifkan opsi
          &ldquo;Data sensitif mentah&rdquo; jika memerlukan nilai asli.
        </p>
      </div>
    </div>
  );
}
