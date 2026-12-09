import styles from "./NewExperiment.module.css";
import { useNavigate } from "react-router-dom";
import { MoveUp } from "lucide-react";
import { useState } from "react";
import { useNewExperiment } from "@features/experiments/mutations";
import { useLabs } from "@features/laboratories/queries";
import type { NewExperiment as NewExperimentType } from "@features/experiments/types";
import RedButton from "@components/SharedComponents/RedButton";
import TransparentButton from "@components/SharedComponents/TransparentButton";
import LabelInput from "@components/SharedComponents/LabelInput";
import LabelSelect from "@components/SharedComponents/LabelSelect";
import { toast } from "@store/toastStore";

type PrivacyMode = "private" | "public";

const NewExperiment = () => {
  const [title, setTitle] = useState<string>("");
  const [tags, setTags] = useState<string>("");
  const [visibilityMode, setVisibilityMode] = useState<PrivacyMode>("private");
  const [sampleCount, setSampleCount] = useState<string>("");
  const [summary, setSummary] = useState<string>("");
  const [notes, setNotes] = useState<string>("");
  const [labId, setLabId] = useState<string>("");

  const navigate = useNavigate();
  const createNewExperiment = useNewExperiment();
  const { labs } = useLabs();

  const labOptions = labs.map((lab) => ({
    id: lab.id,
    name: lab.name,
  }));

  const resetForm = () => {
    setTitle("");
    setTags("");
    setVisibilityMode("private");
    setSampleCount("");
    setSummary("");
    setNotes("");
    setLabId("");
  };

  const handleCreateNewExperiment = () => {
    if (!title.trim()) {
      toast.error("Title is required");
      return;
    }
    if (!labId) {
      toast.error("Choose a laboratory");
      return;
    }

    const samples = Number(sampleCount);
    if (isNaN(samples) || samples < 0) {
      toast.error("Sample count must be a valid number");
      return;
    }

    const payload: NewExperimentType = {
      title: title.trim(),
      labId,
      visibility:
        visibilityMode === "private"
          ? "VISIBILITY_PRIVATE"
          : "VISIBILITY_PUBLIC",
      tags: tags
        .split(",")
        .map((i) => i.trim())
        .filter(Boolean),
      sampleCount: samples,
      summary: summary.trim(),
      notes: notes.trim(),
    };

    createNewExperiment.mutate(payload, {
      onSuccess: () => resetForm(),
    });
  };

  const handleBack = () => {
    navigate("/experiments");
  };

  return (
    <div className={styles.newExperimentContainer}>
      <div className={styles.backButtonContainer}>
        <button
          type="button"
          className={styles.backButton}
          onClick={handleBack}
        >
          <MoveUp className={styles.arrowBack} />
          Experiments
        </button>
      </div>
      <header className={styles.newExperimentHeader}>New experiment</header>
      <section className={styles.mainContainer}>
        <h2 className={styles.mainHeader}>Main</h2>
        <LabelInput upperText="Name *" value={title} setValue={setTitle} />
        <div className={styles.threeInputContainer}>
          <LabelSelect
            upperText="Laboratory *"
            value={labId}
            setValue={setLabId}
            variant="objects"
            options={labOptions}
          />
          <div className={styles.visibilityContainer}>
            <p className={styles.text}>Visibility</p>
            <span className={styles.visibilityOptionsContainer}>
              <div
                className={`${styles.visibilityOption} ${visibilityMode === "private" ? styles.visibilityOptionActive : ""}`}
                onClick={() => setVisibilityMode("private")}
              >
                Private
              </div>
              <div
                className={`${styles.visibilityOption} ${visibilityMode === "public" ? styles.visibilityOptionActive : ""}`}
                onClick={() => setVisibilityMode("public")}
              >
                Public
              </div>
            </span>
            <p className={styles.subText}>
              Public is visible to all employees; private is visible only to you
            </p>
          </div>
          <LabelInput
            upperText="Tags"
            placeholder="ftir, polymer"
            value={tags}
            setValue={setTags}
          />
        </div>
        <LabelInput
          upperText="Number of examples"
          value={sampleCount}
          setValue={setSampleCount}
        />
      </section>
      <section className={styles.description}>
        <LabelInput
          upperText="Results"
          isTextarea={true}
          value={summary}
          setValue={setSummary}
        />
        <LabelInput
          upperText="Laboratory notebook"
          isTextarea={true}
          value={notes}
          setValue={setNotes}
        />
      </section>

      <section className={styles.buttonsContainer}>
        <p className={styles.subText}>
          A new experiment is created with the status "Scheduled." The status
          and metrics are modified on the experiment page.
        </p>
        <div className={styles.buttons}>
          <RedButton
            buttonText={`${createNewExperiment.isPending ? "Creating" : "Create experiment"}`}
            onClickFunction={handleCreateNewExperiment}
          />
          <TransparentButton buttonText="Cancel" onClickFunction={handleBack} />
        </div>
      </section>
    </div>
  );
};

export default NewExperiment;
