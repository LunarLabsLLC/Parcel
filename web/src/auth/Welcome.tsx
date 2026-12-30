import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { Button, Field, Form, Notice } from "@parcel/ui/core";
import {
  ApiError,
  api,
  client,
  projects,
  useSubmission,
  useOnline,
  type Membership,
  type Schema,
} from "../api/client";
import { Failure } from "../api/Feedback";
import { orgPath, usePage } from "../shell/location";
import { Stage } from "./Stage";
import s from "./Stage.module.css";

export function ProjectForm({
  member,
  close,
  stage = false,
}: {
  member?: Membership;
  close: () => void;
  stage?: boolean;
}) {
  const online = useOnline();
  const { go } = usePage();
  const submit = useSubmission<Schema["CreateProjectRequest"]>();
  const organization = useSubmission<Schema["CreateOrganizationRequest"]>();
  const kind = member ? "project" : "organization";
  const [name, setName] = useState("");
  const [slug, setSlug] = useState<string>();
  const address =
    slug ??
    name
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-|-$/g, "")
      .slice(0, 48);
  const create = useMutation({
    mutationFn: async () => {
      const body = { name: name.trim(), slug: address };
      if (!member) {
        const { data } = await api.POST("/orgs", organization(body));
        if (!data) return;
        await client.invalidateQueries({ queryKey: ["/me"] });
        close();
        await go("/welcome?step=project&org=" + orgPath(data));
        return;
      }
      const org = orgPath(member.organization);
      const path = projects(member.organization.id);
      const { data: project } = await api.POST("/orgs/{org}/projects", {
        params: { path: { org: member.organization.id } },
        ...submit({ ...body, description: "" }),
      });
      if (!project) return;
      await client.invalidateQueries({ queryKey: [path] });
      await go("/" + org + "/" + project.slug + "/storage", true);
      document.querySelector<HTMLButtonElement>("[data-create-bucket]")?.focus();
    },
  });
  return (
    <Form
      className={s.form}
      data-stage={stage || undefined}
      onSubmit={(e) => {
        e.preventDefault();
        create.mutate();
      }}
    >
      <Field
        value={name}
        onChange={setName}
        label={member ? "Project name" : "Organization name"}
        name="name"
        autoFocus
        maxLength={100}
        isRequired
      />
      <Field
        label={member ? "Project slug" : "Organization slug"}
        spellCheck="false"
        name="slug"
        value={address}
        onChange={setSlug}
        mono
        isRequired
        maxLength={48}
        minLength={2}
        pattern="[a-z0-9](?:[a-z0-9]|-)*[a-z0-9]"
        hint={"Use 2–48 lowercase letters, numbers or hyphens."}
      />
      {create.error instanceof ApiError && create.error.problem.code === "organization_limit_reached" ? (
        <Notice>Not created. {create.error.problem.detail}</Notice>
      ) : (
        <Failure error={create.error} permission={member ? "project:create" : undefined} />
      )}
      <div className={stage ? "stack" : "actions"}>
        {!stage && <Button onPress={close}>Cancel</Button>}
        <Button
          variant={stage ? "stage" : "primary"}
          size={stage ? "lg" : "md"}
          type="submit"
          isDisabled={!online}
          pending={create.isPending}
        >
          Create {kind}
        </Button>
        {stage && (
          <Button variant="quiet" onPress={close}>
            Back
          </Button>
        )}
      </div>
    </Form>
  );
}
export function Welcome({ member }: { member: Membership }) {
  const { search, update, go } = usePage();
  const step = search.get("step") === "project";

  return (
    <Stage
      welcome={!step}
      title={step ? "Create a project" : "Welcome to Parcel"}
      sub={step ? "A project groups buckets and their objects." : "Your personal organization is ready."}
    >
      {step ? (
        <ProjectForm member={member} stage close={() => update({ step: undefined })} />
      ) : (
        <>
          <Button
            size="lg"
            variant="stage"
            onPress={() => update({ step: "project", org: member.organization.slug }, false)}
          >
            Set up your first project
          </Button>
          <Button variant="quiet" onPress={() => go("/orgs")}>
            Choose organization
          </Button>
        </>
      )}
      <div className={s.steps}>
        <span className="sr">{step ? "Step 2 of 2" : "Step 1 of 2"}</span>
        <span data-current={!step} />
        <span data-current={step} />
      </div>
    </Stage>
  );
}
