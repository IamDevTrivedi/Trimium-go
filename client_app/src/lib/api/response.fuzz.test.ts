import fc from "fast-check";
import { describe, expect, it } from "vitest";
import { toApiError, unwrapEnvelope } from "@/lib/api/response";

const NUM_RUNS = 100;

describe("api response fuzz properties", () => {
  it("toApiError never throws and always reports an ApiError name", () => {
    fc.assert(
      fc.property(fc.jsonValue(), (body) => {
        let result: ReturnType<typeof toApiError> | undefined;
        expect(() => {
          result = toApiError(body);
        }).not.toThrow();
        expect(result?.name).toBe("ApiError");
      }),
      { numRuns: NUM_RUNS },
    );
  });

  it("unwrapEnvelope either returns the metadata or throws a protocol ApiError", () => {
    fc.assert(
      fc.property(fc.jsonValue(), (body) => {
        let result: unknown;
        let thrown: unknown;
        try {
          result = unwrapEnvelope(body);
        } catch (error) {
          thrown = error;
        }

        if (thrown !== undefined) {
          expect(thrown).toMatchObject({
            name: "ApiError",
            kind: "protocol",
          });
          return;
        }

        // Returning without throwing means the body was an envelope with
        // `success: true`; the payload must be its metadata untouched.
        const envelope = body as { success: unknown; metadata: unknown };
        expect(envelope.success).toBe(true);
        expect(result).toBe(envelope.metadata);
      }),
      { numRuns: NUM_RUNS },
    );
  });

  it("unwraps a well-formed envelope to exactly its metadata", () => {
    fc.assert(
      fc.property(
        fc.jsonValue(),
        fc.integer({ min: 0, max: Number.MAX_SAFE_INTEGER }),
        fc.string(),
        (metadata, timestamp, msg) => {
          const unwrapped = unwrapEnvelope({
            success: true,
            timestamp,
            msg,
            metadata,
          });
          expect(unwrapped).toEqual(metadata);
        },
      ),
      { numRuns: NUM_RUNS },
    );
  });
});
