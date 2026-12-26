import React from "react";
import { Card } from "./Card";

export type TStatCard = { label: string; value: string; icon: React.ReactNode; hint?: string };

export const StatGrid: React.FC<{ cards: TStatCard[] }> = ({ cards }) => (
  <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 w-full">
    {cards.map((card) => (
      <Card
        key={card.label}
        className="flex flex-col justify-between gap-4 w-full
        border-[1px] border-gray-300 shadow-none min-h-32"
      >
        <div className="flex items-start justify-between gap-4">
          <p className="text-sm text-gray-500">{card.label}</p>
          <span className="text-color-text-primary bg-(--primary)/15 rounded-md p-2">{card.icon}</span>
        </div>
        <div className="flex flex-col gap-1 text-gray-800">
          <p className="font-semibold text-3xl">{card.value || "0"}</p>
          {card.hint && <p className="text-xs text-gray-500">{card.hint}</p>}
        </div>
      </Card>
    ))}
  </div>
);
