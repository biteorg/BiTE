import { SERVER_URL } from "../constants/urls";
import type {
  TMathsWalletPageKind,
  TPutMathsWalletPage,
} from "../types/mathsWallet";

const jsonOrThrow = async (response: Response) => {
  if (!response.ok) {
    const error = await response.json().catch(() => ({}));
    throw new Error(error.message || `Request failed (${response.status})`);
  }
  return await response.json();
};

class MathsWalletAPI {
  getPages = async ({ kind }: { kind?: TMathsWalletPageKind }) => {
    const query = kind ? `?kind=${kind}` : "";
    const response = await fetch(`${SERVER_URL}/mathswallet/pages${query}`, {
      method: "GET",
      headers: { "Content-type": "application/json" },
    });
    return jsonOrThrow(response);
  };

  getPage = async ({ slug }: { slug: string }) => {
    const response = await fetch(
      `${SERVER_URL}/mathswallet/pages/${encodeURIComponent(slug)}`,
      { method: "GET", headers: { "Content-type": "application/json" } },
    );
    return jsonOrThrow(response);
  };

  putPage = async ({ slug, ...body }: TPutMathsWalletPage) => {
    const response = await fetch(
      `${SERVER_URL}/mathswallet/pages/${encodeURIComponent(slug)}`,
      {
        method: "PUT",
        body: JSON.stringify(body),
        headers: { "Content-type": "application/json" },
      },
    );
    return jsonOrThrow(response);
  };
}

export const mathsWalletAPI = new MathsWalletAPI();
