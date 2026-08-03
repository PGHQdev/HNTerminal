import { Navigate, Route, Router } from "@solidjs/router";
import { render } from "solid-js/web";
import { App } from "./App";
import { getPwa } from "./pwa/register";
import { DEFAULT_SECTION, sectionPath } from "./section/sections";

getPwa();
render(
  () => (
    <Router>
      <Route path="/" component={() => <Navigate href={sectionPath(DEFAULT_SECTION)} />} />
      <Route path="/:section" component={App} />
    </Router>
  ),
  document.getElementById("root")!,
);
