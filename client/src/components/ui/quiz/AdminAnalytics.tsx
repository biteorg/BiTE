import { useQuery } from "@tanstack/react-query";
import React from "react";
import { analyticsAPI } from "../../../api/analytics";
import { addCommasToNumber } from "../../../utils/addCommasToNumber";
import { useFeatureFlagEnabled } from "@posthog/react";
import { MathsWalletsAnalytics } from "./MathsWalletsAnalytics";
import { StatGrid, type TStatCard } from "../shared/StatGrid";
import { formatSeconds } from "../../../utils/formatSeconds";
import type { TAdminAnalytics } from "../../../types/quiz";
import {
  Timer,
  UserPlus,
  Activity,
  Zap,
  Fingerprint,
  FileText,
  HelpCircle,
  MessageSquare,
  Users,
  Clock,
  Trophy,
  Globe,
  MonitorPlay,
  UserCheck,
  GraduationCap,
} from "lucide-react";
import { AlertCard } from "../shared/AlertCard";
import { StatCardSkeleton } from "../shared/StatCardSkeleton";

export const AdminAnalytics: React.FC = () => {
  const { isPending, isError, data, error } = useQuery({
    queryKey: ["admin-analytics"],
    queryFn: () => analyticsAPI.getAdmin(),
  });

  const analyticsData: TAdminAnalytics["data"] = data?.data ?? {
    averageCorrectScorePerQuiz: 0,
    totalAnswers: 0,
    totalAttemptDuration: 0,
    totalQuizzesAttempted: 0,
    totalQuestionsAttempted: 0,
    totalQuestions: 0,
    totalQuizzes: 0,
    totalSiteVisits: 0,
    totalUserSessions: 0,
    totalUsers: 0,
    totalCertificatesAwarded: 0,
  };

  const getValue = (valueInt: number) => {
    if (!valueInt) return "";
    return addCommasToNumber(valueInt);
  };

  const formatDuration = (seconds: number) => formatSeconds(seconds);

  const isMathsWalletsEnabled = useFeatureFlagEnabled("maths-wallets");

  if (isPending) {
    return (
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 w-full">
        {Array.from({ length: 11 }).map((_, i) => (
          <StatCardSkeleton key={i} />
        ))}
      </div>
    );
  }

  if (isError) {
    return (
      <div className="w-full h-[20vh] flex items-center justify-center">
        <AlertCard type={"error"} message={error ? error.message : ""} />
      </div>
    );
  }

  const time = analyticsData.timeOnSite;
  const extras = analyticsData.siteExtras;
  const icon = (I: React.ElementType) => <I className="text-primary w-5 h-5 text-(--primary)" />;

  const sections: { title: string; note?: string; cards: TStatCard[] }[] = [
    {
      title: "Site",
      note: time?.trackingSince
        ? `Time and visitor tracking since ${new Date(time.trackingSince).toLocaleDateString()}. Admin pages are not counted.`
        : "Time tracking starts once visitors arrive after this update. Admin pages are not counted.",
      cards: [
        { label: "Registered Users", value: getValue(analyticsData.totalUsers), icon: icon(Users) },
        { label: "New Sign-ups (30 days)", value: getValue(extras?.signups30d ?? 0) || "0", icon: icon(UserPlus) },
        { label: "Site Visits", value: getValue(analyticsData.totalSiteVisits), icon: icon(Globe) },
        { label: "Site Visits (30 days)", value: getValue(extras?.siteVisits30d ?? 0) || "0", icon: icon(Globe) },
        { label: "Visitors by IP (all time)", value: getValue(extras?.visitorsByIP ?? 0) || "0", icon: icon(Fingerprint) },
        { label: "Unique Visitors (tracked)", value: getValue(time?.uniqueVisitors ?? 0) || "0", icon: icon(Fingerprint) },
        { label: "Active Users (7 days)", value: getValue(time?.activeUsers7d ?? 0) || "0", icon: icon(Activity) },
        { label: "Active Users (30 days)", value: getValue(time?.activeUsers30d ?? 0) || "0", icon: icon(Activity) },
        { label: "Total Time on Site", value: formatDuration(time?.totalSeconds ?? 0), icon: icon(Timer) },
        { label: "User Sessions (logins)", value: getValue(analyticsData.totalUserSessions), icon: icon(UserCheck) },
        { label: "Verified Lightning Addresses", value: getValue(extras?.verifiedRewardAddresses ?? 0) || "0", icon: icon(Zap) },
      ],
    },
    {
      title: "Quizzes & Chess",
      cards: [
        { label: "Total Quizzes", value: getValue(analyticsData.totalQuizzes), icon: icon(FileText) },
        { label: "Total Questions", value: getValue(analyticsData.totalQuestions), icon: icon(HelpCircle) },
        { label: "Total Answers", value: getValue(analyticsData.totalAnswers), icon: icon(MessageSquare) },
        { label: "Avg Score / Quiz", value: `${analyticsData.averageCorrectScorePerQuiz.toFixed(1)}%`, icon: icon(Trophy) },
        { label: "Quizzes Attempted", value: getValue(analyticsData.totalQuizzesAttempted), icon: icon(MonitorPlay) },
        { label: "Questions Attempted", value: getValue(analyticsData.totalQuestionsAttempted), icon: icon(MonitorPlay) },
        { label: "Time Answering Quizzes", value: formatDuration(analyticsData.totalAttemptDuration), icon: icon(Clock) },
        { label: "Time on Quiz Pages", value: formatDuration(time?.quizzesSeconds ?? 0), icon: icon(Timer) },
        { label: "Time on Chess Puzzles", value: formatDuration(time?.chessSeconds ?? 0), icon: icon(Timer) },
        { label: "Certificates Awarded", value: getValue(analyticsData.totalCertificatesAwarded), icon: icon(GraduationCap) },
      ],
    },
  ];

  return (
    <div className="flex flex-col gap-8 w-full">
      {sections.map((section) => (
        <section key={section.title} className="flex flex-col gap-3">
          <div>
            <h2 className="text-lg font-semibold text-(--foreground)">{section.title}</h2>
            {section.note && <p className="text-xs text-(--muted-foreground)">{section.note}</p>}
          </div>
          <StatGrid cards={section.cards} />
        </section>
      ))}
      {isMathsWalletsEnabled && <MathsWalletsAnalytics />}
    </div>
  );
};
