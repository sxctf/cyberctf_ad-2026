import styles from "./Experiments.module.css";
import { Search } from "lucide-react";
import { useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  useExperiments,
  useSearchExperiments,
} from "@features/experiments/queries";
import { useLabs } from "@features/laboratories/queries";
import type { SearchExperimentsPayload } from "@features/experiments/types";
import LabelInput from "@components/SharedComponents/LabelInput";
import LabelSelect from "@components/SharedComponents/LabelSelect";
import RedButton from "@components/SharedComponents/RedButton";
import TransparentButton from "@components/SharedComponents/TransparentButton";
import Table from "@components/SharedComponents/Table";
import HeaderText from "@components/SharedComponents/HeaderText";

type SearchMode = "my" | "institute";

const Experiments = () => {
  const [searchMode, setSearchMode] = useState<SearchMode>("my");
  const navigate = useNavigate();
  const { labs } = useLabs();

  const [name, setName] = useState<string>("");
  const [tag, setTag] = useState<string>("");
  const [ownersLogin, setOwnersLogin] = useState<string>("");
  const [examples, setExamples] = useState<string>("");
  const [status, setStatus] = useState<string>("Any");
  const [visibility, setVisibility] = useState<string>("Any");
  const [labName, setLabName] = useState<string>("");

  const [searchPayload, setSearchPayload] =
    useState<SearchExperimentsPayload | null>(null);

  const {
    experiments: myExperiments,
    isLoading: isMyLoading,
    isError: isMyError,
  } = useExperiments();

  const {
    experiments: searchResults,
    isLoading: isSearchLoading,
    isError: isSearchError,
  } = useSearchExperiments(searchPayload);

  const labNames = labs.map((lab) => lab.name);

  const handleNewExperiment = () => {
    navigate("/experiments/new-experiment");
  };

  const handleSearchExperiment = () => {
    const filter: any = {};

    if (name.trim()) filter.title_prefix = name.trim();
    if (tag.trim()) filter.tag = tag.trim();
    if (ownersLogin.trim()) filter.owner = ownersLogin.trim();
    if (examples.trim() && !isNaN(Number(examples))) {
      filter.min_samples = Number(examples);
    }

    if (status !== "Any") {
      const statusMap: Record<string, string> = {
        Planned: "PLANNED",
        "In progress": "RUNNING",
        Ended: "COMPLETED",
        Failed: "FAILED",
      };
      filter.status = statusMap[status];
    }

    if (visibility !== "Any") {
      filter.visibility = visibility.toUpperCase();
    }

    if (labName) {
      const selectedLab = labs.find((l) => l.name === labName);
      if (selectedLab) filter.lab_id = selectedLab.id;
    }

    setSearchPayload({
      filter,
      limit: 100,
      offset: 0,
    });
  };

  const resetInputs = () => {
    setName("");
    setTag("");
    setOwnersLogin("");
    setExamples("");
    setStatus("Any");
    setVisibility("Any");
    setLabName("");
    setSearchPayload(null);
  };

  const isSearchMode = searchMode === "institute";
  const displayedExperiments = isSearchMode ? searchResults : myExperiments;
  const isLoading = isSearchMode ? isSearchLoading : isMyLoading;
  const isError = isSearchMode ? isSearchError : isMyError;

  const tableHeaders = [
    "NAME",
    "LABORATORY",
    "STATUS",
    "VISIBILITY",
    "OWNER",
    "SAMPLES",
    "UPDATED AT",
  ];

  return (
    <div className={styles.experminentsContainer}>
      <header className={styles.experimentsHeader}>
        <HeaderText
          text="Experiments"
          subText="The search covers the institute’s public experiments as well as your"
        />
        <RedButton
          buttonText="New experiment"
          onClickFunction={handleNewExperiment}
        />
      </header>

      <section className={styles.modePanel}>
        <span
          className={`${styles.modePanelOption} ${searchMode === "my" ? styles.isModeActive : ""}`}
          onClick={() => setSearchMode("my")}
        >
          My experiments
        </span>
        <span
          className={`${styles.modePanelOption} ${searchMode === "institute" ? styles.isModeActive : ""}`}
          onClick={() => setSearchMode("institute")}
        >
          Search within the institute
        </span>
      </section>

      <section>
        {searchMode === "my" ? (
          <section className={styles.myExpSection}>
            <Table
              headRow={tableHeaders}
              variant="experiments"
              isLoading={isMyLoading}
              isError={isMyError}
              body={myExperiments}
            />
          </section>
        ) : (
          <section className={styles.filterSection}>
            <div className={styles.inputRow}>
              <LabelInput
                upperText="Name begins with"
                value={name}
                placeholder="name"
                setValue={setName}
              />
              <LabelSelect
                upperText="Status"
                variant="strings"
                options={["Any", "Planned", "In progress", "Ended", "Failed"]}
                value={status}
                setValue={setStatus}
              />
              <LabelSelect
                upperText="Visibility"
                variant="strings"
                options={["Any", "Public", "Private"]}
                value={visibility}
                setValue={setVisibility}
              />
              <LabelSelect
                upperText="Laboratory"
                variant="strings"
                options={["Any", ...labNames]}
                value={labName}
                setValue={setLabName}
              />
            </div>
            <div className={styles.inputRow}>
              <LabelInput
                upperText="Polymer"
                placeholder="polymer"
                value={tag}
                setValue={setTag}
              />
              <LabelInput
                upperText="Owners login"
                value={ownersLogin}
                placeholder="login"
                setValue={setOwnersLogin}
              />
              <LabelInput
                upperText="No fewer than [number] examples"
                value={examples}
                placeholder="10"
                setValue={setExamples}
              />
            </div>
            <div className={styles.inputRow}>
              <button
                className={styles.searchButton}
                onClick={handleSearchExperiment}
              >
                <Search className={styles.searchIcon} />
                Search
              </button>
              <TransparentButton
                buttonText="Reset"
                onClickFunction={resetInputs}
              />
            </div>

            <Table
              headRow={tableHeaders}
              variant="experiments"
              isLoading={isLoading}
              isError={isError}
              body={displayedExperiments}
            />
          </section>
        )}
      </section>
    </div>
  );
};

export default Experiments;
