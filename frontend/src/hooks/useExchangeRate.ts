"use client";

import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type { ApiResponse } from "@/types/api";

interface ExchangeRateResponse {
  rate: number;
  source: string;
  cached_at: string;
}

interface UseExchangeRateResult {
  rate: number;
  isLoading: boolean;
  source: string;
}

const FALLBACK_RATE = 2650;
const ONE_HOUR_MS = 60 * 60 * 1000;

export function useExchangeRate(): UseExchangeRateResult {
  const { data, isLoading } = useQuery({
    queryKey: ["exchange-rate"],
    queryFn: () =>
      api.get<ApiResponse<ExchangeRateResponse>>("/api/v1/exchange-rate"),
    staleTime: ONE_HOUR_MS,
    retry: 2,
    meta: { fallback: true },
  });

  return {
    rate: data?.data?.rate ?? FALLBACK_RATE,
    isLoading,
    source: data?.data?.source ?? "fallback",
  };
}
