import { lazy, Suspense, useLayoutEffect, useState } from "react";
import { Link } from "@tanstack/react-router";
import { StageHeading } from "../Stage";
import { takeRecoveryLink } from "./link";
import s from "../Stage.module.css";

const RecoveryForm = lazy(() => import("./RecoveryForm"));

export default function Recover({ complete }: { complete: () => void }) {
  const [attempt, restart] = useState(0);
  const [token, setToken] = useState("");
  useLayoutEffect(() => {
    const open = () => {
      const link = takeRecoveryLink();
      if (!link) return;
      setToken(link);
      restart((number) => number + 1);
    };
    open();
    window.addEventListener("parcel-recover", open);
    return () => window.removeEventListener("parcel-recover", open);
  }, []);
  if (!attempt)
    return (
      <>
        <StageHeading title="Ask the operator" sub={<code>{location.host}</code>} />
        <p>
          Parcel sends no email, so it cannot send you a way back in. The operator of {location.host} can give
          you a recovery link, which lets you set a new password. Write to them.
        </p>
        <p>If you have a recovery link, open it again.</p>
        <div className={s.alternate}>
          <Link to="/login" viewTransition>
            Back to sign-in
          </Link>
        </div>
      </>
    );
  return (
    <Suspense fallback={<StageHeading title="" sub={<code>{location.host}</code>} />}>
      <RecoveryForm
        key={attempt}
        attempt={attempt}
        token={token}
        clear={() => setToken("")}
        complete={complete}
      />
    </Suspense>
  );
}
