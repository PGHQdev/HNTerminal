import { describe, expect, test } from "bun:test";
import { CMDLINE_PREFIX } from "../../src/layout/molecules/CommandLine";

test("prefix is >", () => expect(CMDLINE_PREFIX).toBe(">"));
