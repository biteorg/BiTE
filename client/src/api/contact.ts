import { SERVER_URL } from "../constants/urls";

export type TContactMessage = {
  name: string;
  email: string;
  subject: string;
  message: string;
  /** Hidden from people; filled only by spam bots. */
  website: string;
};

/** Emails a Contact page message to support@bitcoinhighschool.com. */
export const sendContactMessage = async (input: TContactMessage) => {
  const response = await fetch(`${SERVER_URL}/contact`, {
    method: "POST",
    body: JSON.stringify(input),
    headers: { "Content-type": "application/json" },
  });
  const body = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new Error(
      body.message ||
        "Your message couldn't be sent just now. Please email support@bitcoinhighschool.com.",
    );
  }
  return body as { status: string; message: string };
};
