import {
  lazy,
  Suspense,
  createContext,
  useContext,
  useEffect,
  useState,
  useSyncExternalStore,
  type ReactNode,
} from "react";
import { useOnline, type Schema } from "../api/client";
import { abort, type Destination, type Job } from "./upload";
import type { Source } from "./drop";
import { createQueue } from "./queue";
const Dock = lazy(() => import("./Dock"));
export type DockState = ReturnType<typeof useDock>;

function useDock() {
  const [store] = useState(createQueue);
  const [visible, show] = useState(false);
  const [small, collapse] = useState(false);
  const [checking, check] = useState(false);
  const [conflict, setConflict] = useState<{ batch: Job[]; keys: Set<string> }>();
  const [error, fail] = useState("");
  const [queue] = useState(() => {
    let checking = false;
    function open() {
      show(true);
      collapse(false);
    }
    return {
      ...store,
      show,
      async add(dest: Destination, files: Source[]) {
        if (!files.length) return;
        open();
        if (checking) {
          fail("Another batch is being checked. Add these files once it finishes.");
          return;
        }
        checking = true;
        check(true);
        fail("");
        try {
          const batch = await store.check(dest, files);
          if (batch.keys.size) setConflict(batch);
          else store.push(batch.batch);
        } catch (e) {
          fail((e as Error).message);
        } finally {
          checking = false;
          check(false);
        }
      },
      async resume(dest: Destination, detail: Schema["MultipartUploadDetail"], file: File) {
        await store.resume(dest, detail, file);
        open();
      },
      async cancelAll() {
        const pending = store.stop();
        await Promise.allSettled(pending.map(abort));
      },
    };
  });
  return { queue, visible, small, collapse, checking, conflict, setConflict, error };
}
const Context = createContext<ReturnType<typeof useDock>["queue"]>(null!);
export const useTransfers = () => useContext(Context);
export function Transfers({
  children,
  expired,
  members,
}: {
  children: ReactNode;
  expired: boolean;
  members: Schema["Me"]["organizations"];
}) {
  const dock = useDock();
  const { queue } = dock;
  const online = useOnline();
  const jobs = useSyncExternalStore(queue.subscribe, queue.snapshot);
  useEffect(() => {
    if (online && !expired && jobs.length) queue.start();
  }, [jobs, online, expired, queue]);

  useEffect(() => queue.suspend(members), [queue, members]);
  useEffect(() => {
    const warn = (event: BeforeUnloadEvent) => {
      if (!queue.active()) return;
      event.preventDefault();
      event.returnValue = true;
    };
    const stop = () => {
      queue.stop();
    };
    window.addEventListener("beforeunload", warn);
    window.addEventListener("parcel-forget", stop);
    return () => {
      window.removeEventListener("beforeunload", warn);
      window.removeEventListener("parcel-forget", stop);
      stop();
    };
  }, [queue]);
  return (
    <Context.Provider value={queue}>
      {children}
      {(dock.visible || dock.conflict) && (
        <Suspense fallback={null}>
          <Dock {...dock} />
        </Suspense>
      )}
    </Context.Provider>
  );
}
