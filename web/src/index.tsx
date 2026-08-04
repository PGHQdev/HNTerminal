import { Navigate, Route, Router } from "@solidjs/router";
import { ErrorBoundary } from "solid-js";
import { render } from "solid-js/web";
import { trackError } from "./analytics";
import { App } from "./App";
import { AboutPage, NotFoundPage, PrivacyPage, TermsPage } from "./pages/meta";
import { getPwa } from "./pwa/register";
import { DEFAULT_SECTION, SECTION_KEYS, sectionPath } from "./section/sections";

// Render-time crashes would otherwise blank #root with no recovery path.
function CrashScreen(err: unknown) {
  trackError("render_crash", String(err));
  return (
    <main class="meta-page">
      <h1>Something broke</h1>
      <p>The page hit an unexpected error. Reloading usually fixes it.</p>
      <p>
        <a href="/top" onClick={() => window.location.reload()}>
          Reload
        </a>
      </p>
    </main>
  );
}

getPwa();
render(
  () => (
    <ErrorBoundary fallback={CrashScreen}>
      <Router>
        <Route path="/" component={() => <Navigate href={sectionPath(DEFAULT_SECTION)} />} />
        <Route path="/about" component={AboutPage} />
        <Route path="/privacy" component={PrivacyPage} />
        <Route path="/terms" component={TermsPage} />
        <Route path="/:section" component={App} matchFilters={{ section: [...SECTION_KEYS] }} />
        <Route path="*rest" component={NotFoundPage} />
      </Router>
    </ErrorBoundary>
  ),
  document.getElementById("root")!,
);
