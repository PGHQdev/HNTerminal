import type { JSX } from "solid-js";
import "../theme/themes.css";
import "./meta.css";

// Static meta pages (/about, /privacy, /terms, 404). Rendered inside the SPA
// but standalone — no section data, no keyboard grid — so they stay readable
// when linked directly from HN/PH comment threads.

const CONTACT_EMAIL = "contact@hnterminal.com";

function MetaPage(props: { title: string; children: JSX.Element }) {
  return (
    <main class="meta-page">
      <header class="meta-header">
        <a class="meta-back" href="/top">
          ← hnterminal
        </a>
        <h1>{props.title}</h1>
      </header>
      {props.children}
      <footer class="meta-footer">
        <a href="/about">about</a> · <a href="/privacy">privacy</a> ·{" "}
        <a href="/terms">terms</a> · <a href={`mailto:${CONTACT_EMAIL}`}>{CONTACT_EMAIL}</a>
      </footer>
    </main>
  );
}

export function AboutPage() {
  return (
    <MetaPage title="About">
      <p>
        HNTerminal is a high-density Hacker News reader: a grid layout with live
        velocity, heat, and controversy signals, switchable themes, and
        keyboard-first navigation. It works offline as an installable PWA.
      </p>
      <p>
        Stories and comments come from public Hacker News APIs. HNTerminal is an
        independent project and is not affiliated with Y&nbsp;Combinator or
        Hacker News.
      </p>
      <p>
        Contact: <a href={`mailto:${CONTACT_EMAIL}`}>{CONTACT_EMAIL}</a> — or use
        the in-app "Request a feature" form.
      </p>
    </MetaPage>
  );
}

export function PrivacyPage() {
  return (
    <MetaPage title="Privacy">
      <p class="meta-updated">Last updated: 2026-08-04</p>
      <h2>No account, no profile</h2>
      <p>
        You can use HNTerminal without signing up or providing any personal
        information. Your preferences (theme, layout) are stored in your
        browser's localStorage and never leave your device.
      </p>
      <h2>Analytics</h2>
      <p>
        We collect anonymous usage data — page views, feature usage, performance
        metrics, and errors — to understand what to improve. We honor
        Do&nbsp;Not&nbsp;Track and Global Privacy Control: if either is enabled,
        analytics never loads. You can also opt out any time with the{" "}
        <code>:analytics off</code> command. Some optional third-party components
        (such as the support widget) load subject to their own policies.
      </p>
      <h2>Waitlist</h2>
      <p>
        If you join the alerts waitlist, we store your email address and chosen
        interests and use them only to contact you about the alerts feature. To
        be removed, email{" "}
        <a href={`mailto:${CONTACT_EMAIL}`}>{CONTACT_EMAIL}</a> from the signed-up
        address.
      </p>
      <h2>Server logs</h2>
      <p>
        Our servers process connection data transiently for rate limiting and
        abuse prevention; it is not retained.
      </p>
      <h2>Questions</h2>
      <p>
        <a href={`mailto:${CONTACT_EMAIL}`}>{CONTACT_EMAIL}</a>
      </p>
    </MetaPage>
  );
}

export function TermsPage() {
  return (
    <MetaPage title="Terms">
      <p class="meta-updated">Last updated: 2026-08-04</p>
      <p>
        HNTerminal is provided free of charge, as-is, without warranty of any
        kind. We may change or discontinue the service at any time.
      </p>
      <p>
        Stories and comments shown here are the property of their respective
        authors and are retrieved from public Hacker News APIs. HNTerminal does
        not claim ownership of that content and is not affiliated with
        Y&nbsp;Combinator.
      </p>
      <p>
        Don't abuse the service: no scraping our API at volume, no attempts to
        disrupt availability, no use of the waitlist with emails that aren't
        yours.
      </p>
      <p>
        Questions: <a href={`mailto:${CONTACT_EMAIL}`}>{CONTACT_EMAIL}</a>
      </p>
    </MetaPage>
  );
}

export function NotFoundPage() {
  return (
    <MetaPage title="404 — no such page">
      <p>
        Nothing lives at this address. Try{" "}
        <a href="/top">the front page</a>.
      </p>
    </MetaPage>
  );
}
