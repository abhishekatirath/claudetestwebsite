import { Link } from "react-router";
import {
  BookOpen,
  Brain,
  Globe2,
  Mic,
  NotebookPen,
  ShieldCheck,
  Smile,
  Target,
} from "lucide-react";
import type { ComponentType } from "react";
import { buttonClasses } from "@/components/ui";

type Feature = {
  icon: ComponentType<{ className?: string }>;
  title: string;
  text: string;
};

const features: Feature[] = [
  {
    icon: Globe2,
    title: "Explore a 3D world",
    text: "Walk Oscar through regions, one per chapter. Visit huts to learn and face the region boss when you are ready.",
  },
  {
    icon: Smile,
    title: "A guide with feelings",
    text: "Oscar cheers, worries, celebrates and gets back up. On phones, wins and mistakes can be felt as a short vibration (you can turn it off).",
  },
  {
    icon: Target,
    title: "Practice that adapts",
    text: "Questions get harder or easier with your answers, and the app suggests which topic to study next.",
  },
  {
    icon: Brain,
    title: "Learn from mistakes",
    text: "Every wrong answer goes to your Mistake Library with the explanation and a follow-up question.",
  },
  {
    icon: NotebookPen,
    title: "Remember formulas and graphs",
    text: "Spaced revision cards bring back formulas, graphs and concepts just before you forget them.",
  },
  {
    icon: Mic,
    title: "Interview Hall",
    text: "Practise answering technical interview questions, then compare with a reviewed model answer.",
  },
];

/** Day 87: public landing page. Makes no promise of marks or selection. */
export function HomePage() {
  return (
    <>
      <section className="mx-auto max-w-6xl px-4 py-16 sm:py-24">
        <p className="font-medium text-xp-700">
          GATE Civil Engineering · Geotechnical first
        </p>
        <h1 className="mt-3 max-w-3xl text-4xl font-bold sm:text-6xl">
          Engineering Quest
        </h1>
        <p className="mt-4 text-xl text-ink-muted">
          Learn. Practise. Level Up. Crack Your Exam.
        </p>
        <p className="mt-6 max-w-prose text-ink-muted">
          A study game for engineering exams: short lessons, practice questions
          with explanations, timed tests in exam style, daily missions and a
          world to explore with Oscar.
        </p>
        <div className="mt-8 flex flex-wrap gap-3">
          <Link to="/register" className={buttonClasses("primary", "lg")}>
            Create your free account
          </Link>
          <Link to="/login" className={buttonClasses("secondary", "lg")}>
            Log in
          </Link>
        </div>
      </section>

      <section
        aria-labelledby="features"
        className="border-t border-line bg-surface"
      >
        <div className="mx-auto max-w-6xl px-4 py-14">
          <h2 id="features" className="text-2xl font-bold">
            What you can do
          </h2>
          <ul className="mt-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {features.map(({ icon: Icon, title, text }) => (
              <li key={title} className="rounded-xl p-5 ring-1 ring-line">
                <Icon className="h-6 w-6 text-brand-600" aria-hidden="true" />
                <h3 className="mt-3 font-semibold">{title}</h3>
                <p className="mt-1 text-sm text-ink-muted">{text}</p>
              </li>
            ))}
          </ul>
        </div>
      </section>

      <section aria-labelledby="trust" className="mx-auto max-w-6xl px-4 py-14">
        <h2 id="trust" className="flex items-center gap-2 text-2xl font-bold">
          <ShieldCheck
            className="h-6 w-6 text-success-600"
            aria-hidden="true"
          />{" "}
          Honest by design
        </h2>
        <ul className="mt-4 max-w-prose list-disc space-y-2 pl-5 text-ink-muted">
          <li>
            Every lesson and question is reviewed by a Civil Engineering subject
            expert before students see it.
          </li>
          <li>
            Questions are marked as official previous-year questions only when
            they really are, with the year.
          </li>
          <li>
            Your scores describe your practice here. We do not predict selection
            or promise marks.
          </li>
          <li>Leaderboards show display names only, and you can opt out.</li>
        </ul>
        <p className="mt-6 flex items-center gap-2 text-sm text-ink-subtle">
          <BookOpen className="h-4 w-4" aria-hidden="true" /> More subjects and
          exams (including SSC JE) are planned after Geotechnical Engineering.
        </p>
      </section>
    </>
  );
}
