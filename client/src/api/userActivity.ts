import { SERVER_URL } from "../constants/urls";

export const getUserActivity = async ({ userID }: { userID: string }) => {
  const response = await fetch(`${SERVER_URL}/user/${encodeURIComponent(userID)}/activity`, {
    method: "GET",
    headers: { "Content-type": "application/json" },
  });
  if (!response.ok) {
    const error = await response.json().catch(() => ({}));
    throw new Error(error.message || `Request failed (${response.status})`);
  }
  return await response.json();
};
