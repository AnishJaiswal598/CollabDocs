import { useEffect } from "react";
import { useRouter } from "next/router";

function appendQuery(url: string, key: string, value?: string) {
  if (!value) return url;
  const hasQ = url.includes("?");
  const sep = hasQ ? "&" : "?";
  return `${url}${sep}${encodeURIComponent(key)}=${encodeURIComponent(value)}`;
}

export default function OAuthFailurePage() {
  const router = useRouter();

  useEffect(() => {
    const returnTo =
      typeof router.query.returnTo === "string"
        ? router.query.returnTo
        : "/login";
    const errorMsg =
      typeof router.query.error === "string" ? router.query.error : undefined;

    const target = appendQuery(returnTo, "error", errorMsg);
    router.replace(target);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [router.query.returnTo, router.query.error]);

  return null;
}
