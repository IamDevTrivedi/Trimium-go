import { expect } from "@playwright/test";
import {
  cardTitle,
  ENVELOPE,
  fillSignInForm,
  mockApi,
  mockSignInMfaRequired,
  mockSignInWithMfaSuccess,
  VALID_PASSWORD,
} from "./helpers";
import { clientTest } from "./fixtures";

clientTest.describe("journeys", () => {
  clientTest(
    "sign-up: link, verify, create, land on sign-in",
    async ({ page }) => {
      await mockApi(page, "POST", "/auth/signup/init", ENVELOPE(null));
      await mockApi(page, "POST", "/auth/signup/verify", ENVELOPE(null));
      await mockApi(
        page,
        "GET",
        "/auth/signup/username-availability",
        ENVELOPE({ username: "e2e_user", available: true }),
      );
      await mockApi(page, "POST", "/auth/signup/create", ENVELOPE(null));

      await page.goto("/signup/init");
      await page
        .getByRole("textbox", { name: "Email" })
        .fill("new-user@example.com");
      await page
        .getByRole("button", { name: "Send verification link" })
        .click();

      await expect(cardTitle(page, "Check your inbox")).toBeVisible();
      await expect(
        page.getByText("new-user@example.com", { exact: true }),
      ).toBeVisible();

      // Opening the emailed link verifies the cid and redirects to /signup/create.
      const cid = "e2e-cid-123";
      await page.goto(`/signup/verify?cid=${cid}`);
      await expect(page).toHaveURL(`/signup/create?cid=${cid}`);
      await expect(
        cardTitle(page, "Finish creating your account"),
      ).toBeVisible();

      // Names must contain only letters, spaces, hyphens and apostrophes.
      await page.getByRole("textbox", { name: "First name" }).fill("Ada");
      await page.getByRole("textbox", { name: "Last name" }).fill("Lovelace");
      await page.getByRole("textbox", { name: "Username" }).fill("e2e_user");
      await page
        .getByRole("textbox", { name: "Password" })
        .fill(VALID_PASSWORD);
      await page.getByRole("button", { name: "Create account" }).click();

      // create-page.tsx replaces to /signin/common once the account is created.
      await expect(page).toHaveURL("/signin/common");
    },
  );

  clientTest(
    "sign-in with MFA: OTP verification lands on workspaces",
    async ({ page }) => {
      await mockSignInMfaRequired(page);
      await mockSignInWithMfaSuccess(page);

      await page.goto("/signin/common");
      await fillSignInForm(page, "mfa-user@example.com", VALID_PASSWORD);
      await page.getByRole("button", { name: "Sign in" }).click();

      // flow: SHOW_MFA_PAGE makes common-page remember the pending sign-in and
      // replace to /signin/with-mfa.
      await expect(page).toHaveURL("/signin/with-mfa");
      await expect(cardTitle(page, "Verify your sign-in")).toBeVisible();
      // The pending email appears inside the card description sentence.
      await expect(
        page.locator('[data-slot="card-description"]', {
          hasText: "mfa-user@example.com",
        }),
      ).toBeVisible();
      await expect(page.locator('[data-slot="input-otp-slot"]')).toHaveCount(6);

      // The OTP component listens on its own hidden-style input.
      await page.locator("#sign-in-with-mfa-code").fill("123456");
      await page.getByRole("button", { name: "Verify and sign in" }).click();

      await expect(page).toHaveURL("/workspaces");
      await expect(
        page.getByRole("heading", { name: "Hello World" }),
      ).toBeVisible();
    },
  );

  clientTest(
    "reset password: link, verify, set new, land on sign-in",
    async ({ page }) => {
      await mockApi(page, "POST", "/auth/reset-password/init", ENVELOPE(null));
      await mockApi(
        page,
        "POST",
        "/auth/reset-password/verify",
        ENVELOPE(null),
      );
      await mockApi(
        page,
        "POST",
        "/auth/reset-password/complete",
        ENVELOPE(null),
      );

      await page.goto("/reset-password/init");
      await page
        .getByRole("textbox", { name: "Email" })
        .fill("reset-user@example.com");
      await page.getByRole("button", { name: "Send reset link" }).click();

      await expect(cardTitle(page, "Check your inbox")).toBeVisible();
      await expect(
        page.getByText("reset-user@example.com", { exact: true }),
      ).toBeVisible();

      // Opening the emailed link verifies the rid and redirects to the form.
      const rid = "e2e-rid-456";
      await page.goto(`/reset-password/verify?rid=${rid}`);
      await expect(page).toHaveURL(`/reset-password/complete?rid=${rid}`);
      await expect(cardTitle(page, "Set your new password")).toBeVisible();

      await page
        .getByRole("textbox", { name: "New password" })
        .fill("BrandNewE2ePass!2026");
      await page.getByRole("button", { name: "Set new password" }).click();

      // complete-page.tsx replaces to /signin/common once the password is set.
      await expect(page).toHaveURL("/signin/common");
    },
  );
});
