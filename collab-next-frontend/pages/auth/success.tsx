import { useEffect } from "react";
import { useRouter } from "next/router";

export default function OAuthSuccessPage() {
  const router = useRouter();

  useEffect(() => {
    const returnTo =
      typeof router.query.returnTo === "string" ? router.query.returnTo : "/";
    // replace so URL is clean and no history entry
    router.replace(returnTo);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [router.query.returnTo]);

  return null;
}
