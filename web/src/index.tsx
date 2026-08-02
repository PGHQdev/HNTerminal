import { render } from "solid-js/web";
import { App } from "./App";
import { getPwa } from "./pwa/register";

getPwa();
render(() => <App />, document.getElementById("root")!);
