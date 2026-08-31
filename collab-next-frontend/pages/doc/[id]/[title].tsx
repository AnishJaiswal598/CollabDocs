import dynamic from "next/dynamic";
import { useRouter } from "next/router";
import Layout from "../../../components/Layout";

const LocalEditor = dynamic(() => import("../../../components/LocalEditor"), {
  ssr: false,
});

export default function DocWithTitlePage() {
  const router = useRouter();
  const { id } = router.query;

  return (
    <Layout>
      <section style={{ padding: "2.5rem 0" }}>
        <LocalEditor
          key={typeof id === "string" ? id : undefined}
          docId={typeof id === "string" ? id : ""}
        />
      </section>
    </Layout>
  );
}
