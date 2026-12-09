import { useState } from "react";
import styles from "./Administration.module.css";
import { useCreateLabAdmin } from "@features/laboratories/mutations";
import { useLabs } from "@features/laboratories/queries";
import { useAdminBookings } from "@features/bookings/queries";
import { toast } from "@store/toastStore";
import LabelSelect from "@components/SharedComponents/LabelSelect";
import Table from "@components/SharedComponents/Table";
import LabelInput from "@components/SharedComponents/LabelInput";
import RedButton from "@components/SharedComponents/RedButton";
import HeaderText from "@components/SharedComponents/HeaderText";
import ErrorMessage from "@components/SharedComponents/ErrorMessage";

type PageMode = "allBookings" | "newLab";

const Administration = () => {
  const createLab = useCreateLabAdmin();
  const { labs } = useLabs();
  const { bookings, isLoading, isError, error } = useAdminBookings();

  const labNames = labs.map((lab) => lab.name);

  const [pageMode, setPageMode] = useState<PageMode>("allBookings");
  const [labId, setLabId] = useState<string>("");
  const [name, setName] = useState<string>("");
  const [address, setAddress] = useState<string>("");
  const [capacity, setCapacity] = useState<string>("");
  const [equipment, setEquipment] = useState<string>("");
  const [description, setDescription] = useState<string>("");
  const [selectedLabName, setSelectedLabName] = useState<string>("");

  const filteredBookings = selectedLabName
    ? bookings.filter((b) => b.labName === selectedLabName)
    : bookings;

  const handleCreateNewLab = () => {
    if (!labId || !name) {
      toast.error("Fill required fields");
      return;
    }

    const newLab = {
      id: labId,
      name: name,
      building: address,
      capacity: Number(capacity) || 0,
      equipment: equipment
        .split("\n")
        .map((item) => item.trim())
        .filter(Boolean),
      description: description,
    };

    createLab.mutate(newLab);
  };

  const AdminText = () => {
    return <p className={styles.onlyForAdminText}>ONLY FOR ADMINISTRATORS</p>;
  };

  return (
    <div className={styles.adminContainer}>
      <header className={styles.adminHeader}>
        <HeaderText text="Administration" upperText={<AdminText />} />
      </header>

      <section className={styles.modePanel}>
        <span
          className={`${styles.modePanelOption} ${pageMode === "allBookings" ? styles.isModeActive : ""}`}
          onClick={() => setPageMode("allBookings")}
        >
          All bookings
        </span>
        <span
          className={`${styles.modePanelOption} ${pageMode === "newLab" ? styles.isModeActive : ""}`}
          onClick={() => setPageMode("newLab")}
        >
          Create new laboratory
        </span>
      </section>

      <section className={styles.adminPageSection}>
        {pageMode === "allBookings" ? (
          <section className={styles.adminPageFilterSection}>
            <LabelSelect
              upperText="Laboratory"
              variant="strings"
              value={selectedLabName}
              setValue={setSelectedLabName}
              options={labNames}
            />
            {isError ? (
              <ErrorMessage
                text={`Failed to load bookings: ${error?.message ?? "Unknown error"}`}
              />
            ) : (
              <Table
                headRow={[
                  "TIME",
                  "LABORATORY",
                  "USER",
                  "PURPOSE",
                  "ACCESS",
                  "STATUS",
                  "ID",
                  "CREATED AT",
                ]}
                variant="bookingsForAdmin"
                isLoading={isLoading}
                isError={isError}
                body={filteredBookings}
              />
            )}
          </section>
        ) : (
          <>
            <div className={styles.inputLine}>
              <LabelInput
                upperText="Laboratory ID *"
                placeholder="spectro-2"
                value={labId}
                setValue={setLabId}
              />
              <LabelInput upperText="Name *" value={name} setValue={setName} />
            </div>
            <div className={styles.inputLine}>
              <LabelInput
                upperText="Building and classroom"
                value={address}
                setValue={setAddress}
              />
              <LabelInput
                upperText="Capacity"
                value={capacity}
                setValue={setCapacity}
              />
            </div>
            <LabelInput
              isTextarea={true}
              upperText="Equipment — one item per line"
              value={equipment}
              setValue={setEquipment}
            />
            <LabelInput
              isTextarea={true}
              upperText="Description"
              value={description}
              setValue={setDescription}
            />
          </>
        )}
      </section>
      {pageMode === "newLab" && (
        <div className={styles.buttonContainer}>
          <RedButton
            buttonText="Create a lab"
            onClickFunction={handleCreateNewLab}
          />
        </div>
      )}
    </div>
  );
};

export default Administration;
