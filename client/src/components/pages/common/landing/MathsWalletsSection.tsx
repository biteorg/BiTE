import React from "react";
import { SCNButton } from "../../../ui/shared/button";
import {
  Wallet,
  Layers,
  Bitcoin,
  BookOpen,
  ArrowRight,
  CheckCircle2,
  Smartphone,
} from "lucide-react";
import { Link } from "react-router-dom";
import { useAuthStore } from "../../../../stores/auth";

/** Homepage advert for Maths Wallets (shown with the "maths-wallets" flag). */
export const MathsWalletsSection: React.FC = () => {
  const auth = useAuthStore((state) => state.auth);
  const isLoggedInUser = !!auth.accessToken && auth.user.role === "USER";

  return (
    <section
      id="maths-wallets"
      className="py-24 bg-slate-50/60 relative overflow-hidden"
    >
      {/* Background decoration */}
      <div
        className="absolute top-1/2 right-0 -translate-y-1/2 translate-x-1/2
        w-[500px] h-[500px] bg-amber-100 rounded-full blur-[120px]
        -z-10 opacity-60"
      />

      <div className="container mx-auto px-4 max-w-6xl">
        <div className="grid md:grid-cols-2 gap-16 items-center">
          {/* Copy */}
          <div className="space-y-6">
            <div
              className="inline-flex items-center gap-2 px-3 py-1 rounded-full
              bg-amber-50 text-amber-700 text-sm font-semibold border
              border-amber-100"
            >
              <Wallet size={14} />
              <span>Hack &amp; Learn</span>
            </div>

            <h2 className="text-4xl md:text-5xl font-bold text-gray-900 leading-tight">
              Hack Bitcoin Wallets, Learn the{" "}
              <span className="text-[oklch(0.749_0.154_70.67)]">Maths</span>
            </h2>

            <p className="text-lg text-gray-600 leading-relaxed">
              Every wallet is locked with real cryptography, from ciphers a
              child could break to the post-quantum maths built to outlast
              tomorrow's computers. Crack the maths, keep the sats, and find
              out why the strong wallets stay safe.
            </p>

            <div className="space-y-4 pt-4">
              <div className="flex items-start gap-4">
                <div className="p-2 bg-blue-50 rounded-lg text-blue-600 mt-1">
                  <Layers size={20} />
                </div>
                <div>
                  <h4 className="font-bold text-gray-900">
                    Four Levels of Security
                  </h4>
                  <p className="text-gray-600">
                    Dangerously simple, somewhat practical, today's standard
                    and post-quantum: see exactly where each one breaks.
                  </p>
                </div>
              </div>

              <div className="flex items-start gap-4">
                <div className="p-2 bg-orange-50 rounded-lg text-orange-600 mt-1">
                  <Bitcoin size={20} />
                </div>
                <div>
                  <h4 className="font-bold text-gray-900">
                    Real Sats for Real Cracks
                  </h4>
                  <p className="text-gray-600">
                    The first 10 players to crack each puzzle wallet get 100
                    sats, and a 500-sat bounty waits for whoever breaks a Level
                    3 or 4 wallet.
                  </p>
                </div>
              </div>

              <div className="flex items-start gap-4">
                <div className="p-2 bg-green-50 rounded-lg text-green-600 mt-1">
                  <BookOpen size={20} />
                </div>
                <div>
                  <h4 className="font-bold text-gray-900">
                    Learn the Maths Behind It
                  </h4>
                  <p className="text-gray-600">
                    Every wallet links to a maths wiki: primes, elliptic
                    curves, lattices and hash functions, step by step.
                  </p>
                </div>
              </div>
            </div>

            <div className="flex flex-col sm:flex-row gap-4 pt-6">
              {isLoggedInUser ? (
                <SCNButton
                  asChild
                  size="lg"
                  className="rounded-full px-8 shadow-lg shadow-purple-100"
                >
                  <Link to="/u/maths-wallets">
                    Start Hacking
                    <ArrowRight className="ml-2 w-4 h-4" />
                  </Link>
                </SCNButton>
              ) : (
                <>
                  <SCNButton
                    asChild
                    size="lg"
                    className="rounded-full px-8 shadow-lg shadow-purple-100"
                  >
                    <Link to="/auth/signup">Start Hacking</Link>
                  </SCNButton>
                  <SCNButton
                    asChild
                    variant="outline"
                    size="lg"
                    className="rounded-full px-8 border-gray-200"
                  >
                    <Link to="/auth/signin">
                      Sign In to Play
                      <ArrowRight className="ml-2 w-4 h-4" />
                    </Link>
                  </SCNButton>
                </>
              )}
            </div>

            <p className="flex items-center gap-2 text-sm text-gray-500">
              <Smartphone size={16} />
              Plays in your browser. Android apps are optional.
            </p>
          </div>

          {/* Picture */}
          <div className="relative">
            <div
              className="bg-gradient-to-br from-slate-50 to-white p-3 rounded-3xl
              border border-gray-100 shadow-xl shadow-slate-100/50"
            >
              <img
                src="/images/maths-wallets-homepage.webp"
                srcSet="/images/maths-wallets-homepage-832.webp 832w, /images/maths-wallets-homepage.webp 1248w"
                sizes="(min-width: 768px) 560px, 100vw"
                width={1248}
                height={832}
                loading="lazy"
                decoding="async"
                alt="A leather wallet embossed with Euler's product formula for the Riemann zeta function, surrounded by Bitcoin coins"
                className="w-full h-auto rounded-2xl"
              />
              <p className="px-2 pt-3 pb-1 text-sm text-gray-500">
                Euler's product formula for the Riemann Zeta function: Every
                whole number is built from primes, the same primes an RSA
                wallet's lock rests on.
              </p>
            </div>

            {/* Floaty */}
            <div
              className="absolute -top-6 right-4 md:-right-6 p-4 bg-white rounded-2xl
              shadow-lg border border-gray-100 animate-float"
            >
              <div className="flex items-center gap-3">
                <div
                  className="w-8 h-8 bg-green-100 rounded-full flex items-center
                  justify-center text-green-600"
                >
                  <CheckCircle2 size={16} />
                </div>
                <div>
                  <p className="text-sm font-bold text-gray-900">
                    Wallet cracked!
                  </p>
                  <p className="text-xs font-bold text-amber-600">+100 sats</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
};
