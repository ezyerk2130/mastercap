"use client";

import { formatCurrencyTZS, formatCurrencyUSD } from "@/lib/utils";
import { useExchangeRate } from "@/hooks/useExchangeRate";

interface CurrencyDisplayProps {
  amountUSD: number;
  exchangeRate?: number;
  showBoth?: boolean;
  className?: string;
}

export function CurrencyDisplay({
  amountUSD,
  exchangeRate: exchangeRateOverride,
  showBoth = true,
  className = "",
}: CurrencyDisplayProps) {
  const { rate: liveRate } = useExchangeRate();
  const exchangeRate = exchangeRateOverride ?? liveRate;
  const amountTZS = amountUSD * exchangeRate;

  if (!showBoth) {
    return <span className={className}>{formatCurrencyUSD(amountUSD)}</span>;
  }

  return (
    <span className={className}>
      <span className="font-medium">{formatCurrencyUSD(amountUSD)}</span>
      <span className="text-muted-foreground ml-1 text-sm">
        ({formatCurrencyTZS(amountTZS)})
      </span>
    </span>
  );
}
