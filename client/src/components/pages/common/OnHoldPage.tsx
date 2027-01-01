import React from "react";

/**
 * Shown for every address while BitcoinHighSchool.com is on hold (January 2027).
 * The rest of the app is still in the code: to bring the site back, revert the
 * pull request that added this page (main.tsx renders <App /> again).
 */
export const OnHoldPage: React.FC = () => (
  <main className="min-h-screen bg-(--clr-background) flex items-center justify-center px-5 py-12">
    <div className="w-full max-w-xl rounded-2xl bg-white shadow-sm border border-(--border) p-8 sm:p-10">
      <img src="/images/bite-logo.png" alt="BiTE" className="h-14 w-auto mb-6" />
      <h1 className="text-2xl sm:text-3xl font-bold text-(--foreground) mb-6">
        BitcoinHighSchool.com is on hold
      </h1>
      <div className="space-y-4 text-base leading-relaxed text-(--secondary-foreground)">
        <p>This project has been put on hold by its proprietor Maali Marvin.</p>
        <p>
          He is now focusing his efforts on his AI SaaS business, whose website is at{" "}
          <a
            href="https://gradescriptug.com"
            className="font-semibold text-(--primary-hover) underline underline-offset-2"
          >
            GradeScriptUg.com
          </a>
          . This will drive all his EdTech innovations for the year 2027.
        </p>
      </div>
      <a
        href="https://gradescriptug.com"
        className="mt-7 mb-7 inline-flex items-center justify-center rounded-lg bg-(--primary) hover:bg-(--primary-hover) px-6 py-3 font-semibold text-white transition-colors"
      >
        Visit GradeScriptUg.com
      </a>
      <div className="space-y-4 text-base leading-relaxed text-(--secondary-foreground)">
        <p>The code to this site is open source, and you are free to use it.</p>
        <p>
          For business related queries about this project, contact{" "}
          <a
            href="mailto:support@bitcoinhighschool.com"
            className="font-semibold text-(--primary-hover) underline underline-offset-2"
          >
            support@bitcoinhighschool.com
          </a>{" "}
          before 7 January 2027.
        </p>
      </div>
    </div>
  </main>
);
