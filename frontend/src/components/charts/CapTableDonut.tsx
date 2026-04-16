"use client";

import { useEffect, useRef, useCallback } from "react";
import * as d3 from "d3";
import { useRouter } from "next/navigation";
import { cn } from "@/lib/utils";

export interface DonutSegment {
  shareholderId: string;
  name: string;
  shares: number;
  percentage: number;
}

interface CapTableDonutProps {
  data: DonutSegment[];
  className?: string;
}

const COLOR_PALETTE = [
  "#2563eb", "#7c3aed", "#db2777", "#ea580c", "#d97706",
  "#65a30d", "#0d9488", "#0284c7", "#6366f1", "#e11d48",
  "#9333ea", "#c026d3", "#059669", "#ca8a04", "#dc2626",
  "#4f46e5", "#0891b2", "#16a34a", "#f59e0b", "#8b5cf6",
];

export function CapTableDonut({ data, className }: CapTableDonutProps) {
  const svgRef = useRef<SVGSVGElement>(null);
  const tooltipRef = useRef<HTMLDivElement>(null);
  const router = useRouter();

  const renderChart = useCallback(() => {
    if (!svgRef.current || data.length === 0) return;

    const svg = d3.select(svgRef.current);
    svg.selectAll("*").remove();

    const container = svgRef.current.parentElement;
    if (!container) return;

    const width = container.clientWidth;
    const height = Math.min(width, 400);
    const radius = Math.min(width, height) / 2 - 20;

    svg.attr("viewBox", `0 0 ${width} ${height}`);

    const g = svg
      .append("g")
      .attr("transform", `translate(${width / 2},${height / 2})`);

    const color = d3
      .scaleOrdinal<string>()
      .domain(data.map((d) => d.shareholderId))
      .range(COLOR_PALETTE);

    const pie = d3
      .pie<DonutSegment>()
      .value((d) => d.shares)
      .sort(null)
      .padAngle(0.02);

    const arc = d3
      .arc<d3.PieArcDatum<DonutSegment>>()
      .innerRadius(radius * 0.55)
      .outerRadius(radius);

    const hoverArc = d3
      .arc<d3.PieArcDatum<DonutSegment>>()
      .innerRadius(radius * 0.55)
      .outerRadius(radius + 8);

    const arcs = g
      .selectAll("path")
      .data(pie(data))
      .enter()
      .append("path")
      .attr("d", arc)
      .attr("fill", (d) => color(d.data.shareholderId))
      .attr("stroke", "white")
      .attr("stroke-width", 2)
      .style("cursor", "pointer")
      .attr("role", "button")
      .attr("aria-label", (d) => `${d.data.name}: ${d.data.percentage.toFixed(1)}%`);

    arcs
      .on("mouseenter", function (event, d) {
        d3.select(this)
          .transition()
          .duration(150)
          .attr("d", hoverArc as unknown as string);

        const tooltip = tooltipRef.current;
        if (tooltip) {
          tooltip.innerHTML = `
            <div class="font-semibold">${d.data.name}</div>
            <div class="text-sm text-gray-600">${d.data.shares.toLocaleString()} shares</div>
            <div class="text-sm font-medium">${d.data.percentage.toFixed(1)}%</div>
          `;
          tooltip.style.opacity = "1";
          tooltip.style.left = `${event.offsetX + 12}px`;
          tooltip.style.top = `${event.offsetY - 12}px`;
        }
      })
      .on("mousemove", function (event) {
        const tooltip = tooltipRef.current;
        if (tooltip) {
          tooltip.style.left = `${event.offsetX + 12}px`;
          tooltip.style.top = `${event.offsetY - 12}px`;
        }
      })
      .on("mouseleave", function () {
        d3.select(this)
          .transition()
          .duration(150)
          .attr("d", arc as unknown as string);

        const tooltip = tooltipRef.current;
        if (tooltip) {
          tooltip.style.opacity = "0";
        }
      })
      .on("click", (_event, d) => {
        router.push(`/cap-table?shareholder=${d.data.shareholderId}`);
      });

    // Center text
    g.append("text")
      .attr("text-anchor", "middle")
      .attr("dy", "-0.2em")
      .attr("class", "text-2xl font-bold fill-gray-900")
      .text(data.reduce((sum, d) => sum + d.shares, 0).toLocaleString());

    g.append("text")
      .attr("text-anchor", "middle")
      .attr("dy", "1.2em")
      .attr("class", "text-sm fill-gray-500")
      .text("Total Shares");
  }, [data, router]);

  useEffect(() => {
    renderChart();

    const handleResize = () => renderChart();
    window.addEventListener("resize", handleResize);
    return () => window.removeEventListener("resize", handleResize);
  }, [renderChart]);

  if (data.length === 0) {
    return null;
  }

  return (
    <div className={cn("relative", className)}>
      <svg ref={svgRef} className="w-full" preserveAspectRatio="xMidYMid meet" />
      <div
        ref={tooltipRef}
        className="pointer-events-none absolute rounded-lg border bg-white px-3 py-2 shadow-lg opacity-0 transition-opacity duration-150"
        style={{ opacity: 0 }}
      />
      {/* Legend */}
      <div className="mt-4 flex flex-wrap justify-center gap-3">
        {data.map((segment, i) => (
          <button
            key={segment.shareholderId}
            onClick={() => router.push(`/cap-table?shareholder=${segment.shareholderId}`)}
            className="flex items-center gap-1.5 rounded-md px-2 py-1 text-sm hover:bg-gray-100 transition-colors"
          >
            <span
              className="inline-block h-3 w-3 rounded-full flex-shrink-0"
              style={{ backgroundColor: COLOR_PALETTE[i % COLOR_PALETTE.length] }}
            />
            <span className="text-gray-700 truncate max-w-[120px]">{segment.name}</span>
            <span className="text-gray-400 text-xs">{segment.percentage.toFixed(1)}%</span>
          </button>
        ))}
      </div>
    </div>
  );
}
