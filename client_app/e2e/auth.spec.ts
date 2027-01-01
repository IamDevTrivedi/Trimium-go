import { expect } from "@playwright/test";
import {
  fillSignInForm,
  mockSignInInvalidCredentials,
  mockSignInSuccess,
  VALID_PASSWORD,
} from "./helpers";
import { clientTest } from "./fixtures";

clientTest.describe("auth", () => {
  clientTest(
    "sign-in with valid credentials lands on workspaces",
    async ({ page }) => {
      await mockSignInSuccess(page);

      await page.goto("/signin/common");
      await fillSignInForm(page, "user@example.com", VALID_PASSWORD);
      await page.getByRole("button", { name: "Sign in" }).click();

      // common-page redirects to WORKSPACES_ROUTE once the store listener
      // dispatches tokenIssued for the mocked access_token.
      await expect(page).toHaveURL("/workspaces");
      await expect(
        page.getByRole("heading", { name: "Hello World" }),
      ).toBeVisible();
    },
  );

  clientTest(
    "sign-in with bad credentials shows the error alert",
    async ({ page }) => {
      await mockSignInInvalidCredentials(page);

      await page.goto("/signin/common");
      await fillSignInForm(page, "user@example.com", "wrong-password-1!");
      await page.getByRole("button", { name: "Sign in" }).click();

      // Several elements have the alert role (e.g. Next's route announcer), so
      // pin the destructive form alert by its text.
      await expect(
        page
          .getByRole("alert")
          .filter({ hasText: "Invalid email or password" }),
      ).toBeVisible();
    },
  );

  clientTest(
    "unauthenticated /account redirects to sign-in",
    async ({ page }) => {
      // The anonymous /auth/refresh mock from the fixture makes the
      // AuthenticatedGuard resolve to status "anonymous" and bounce the visit.
      await page.goto("/account");

      await expect(page).toHaveURL("/signin/common?next=%2Faccount");
      await expect(page.getByRole("textbox", { name: "Email" })).toBeVisible();
    },
  );

  clientTest("unknown route renders the not-found page", async ({ page }) => {
    await page.goto("/nope");

    await expect(
      page.getByRole("heading", { name: "Page not found" }),
    ).toBeVisible();
  });
});
