// The settings page's state and its two requests, without the view: the
// form as GET /setting returns it, saved with PUT /setting in the shape
// the old dialog sent (integers where it parsed them). The DNS mode is not
// one of its fields: the DNS settings dialog owns that decision, and a copy
// held here would put a stale mode back the next time anything is saved.
import { computed, reactive, ref } from "vue";
import {
  getRemoteGFWListVersion,
  getSetting,
  getTouch,
  putSetting,
} from "@/api";
import { watchConnected } from "@/api/connect";
import { errorText } from "@/api/errors";
import { openDialog } from "@/composables/useDialog";
import { useNotify } from "@/composables/useNotify";
import HwidWarning from "@/dialogs/HwidWarning.vue";
import type { Setting } from "@/api/types";
import { openLoading } from "@/composables/useLoading";
import { useAppStore } from "@/stores/app";
import { runningOf } from "@/views/nodes/model";

export const defaultForm = () => ({
  transparent: "close",
  transparentType: "tproxy",
  ipforward: false,
  forwardKillSwitch: false,
  portSharing: false,
  tproxyExcludedInterfaces: "",
  tunAutoRoute: true,
  tunRouteShellType: "",
  tunRouteShellPath: "",
  tunSetupScript: "",
  tunTeardownScript: "",
  tunExcludeProcesses: "",
  pacMode: "whitelist",
  pacAutoUpdateMode: "none",
  pacAutoUpdateIntervalHour: 0,
  subscriptionAutoUpdateMode: "none",
  subscriptionAutoUpdateIntervalHour: 0,
  proxyModeWhenSubscribe: "direct",
  autoRestartCore: false,
  tcpFastOpen: "default",
  logLevel: "info",
  nodeProbeMode: "",
  nodeProbeUrl: "",
  inboundSniffing: "disable",
  routeOnly: false,
  muxOn: "no",
  mux: 8,
});
export type SettingForm = ReturnType<typeof defaultForm>;

/** what PUT /setting takes; the numbers are parsed, as the old dialog did */
export function toRequest(form: SettingForm): Setting {
  return {
    ...form,
    pacAutoUpdateIntervalHour: parseInt(String(form.pacAutoUpdateIntervalHour)),
    subscriptionAutoUpdateIntervalHour: parseInt(
      String(form.subscriptionAutoUpdateIntervalHour),
    ),
    mux: parseInt(String(form.mux)),
  } as Setting;
}

export function useSettings() {
  const store = useAppStore();
  const notify = useNotify();
  const sendHWID = ref(false);
  const initialHWID = ref(false);
  let retainHWID: Record<number, string> = {};
  async function setHWID(value: boolean) {
    if (!value && initialHWID.value) {
      try {
        const { touch } = await getTouch();
        const current = touch.subscriptions.filter(
          (s) => s.databaseId && /^https:\/\//i.test(s.address),
        );
        retainHWID = {};
        if (current.length) {
          const recipients = current
            .map(
              (s) =>
                `#${s.id} ${s.remarks ? s.remarks + " (" + s.host + ")" : s.host}`,
            )
            .join(", ");
          const choice = await openDialog<boolean>(
            HwidWarning,
            { recipients },
            { width: 480 },
          ).result;
          if (choice === undefined) return;
          if (!choice)
            retainHWID = Object.fromEntries(
              current.map((s) => [s.databaseId, s.address]),
            );
        }
      } catch (err) {
        notify.warning(errorText(err));
        return;
      }
    }
    sendHWID.value = value;
  }
  const form = reactive(defaultForm());
  const ready = ref(false);
  const saved = ref("");
  const dirty = computed(
    () =>
      ready.value &&
      (JSON.stringify(form) !== saved.value ||
        sendHWID.value !== initialHWID.value),
  );
  const localGFWListVersion = ref("");
  const localGeositeVersion = ref("");
  const remoteGFWListVersion = ref("");

  async function load() {
    const res = await getSetting();
    initialHWID.value = sendHWID.value = res.setting.sendHWID === true;
    retainHWID = {};
    for (const key of Object.keys(form) as (keyof SettingForm)[]) {
      if (key in res.setting)
        (form as Record<string, unknown>)[key] = res.setting[key];
    }
    localGFWListVersion.value = res.localGFWListVersion ?? "";
    localGeositeVersion.value = res.localGeositeVersion ?? "";
    if (store.lite) form.transparentType = "system_proxy";
    saved.value = JSON.stringify(form);
    ready.value = true;
    return res.setting;
  }

  async function loadRemoteVersion(): Promise<void> {
    remoteGFWListVersion.value = (
      await getRemoteGFWListVersion()
    ).remoteGFWListVersion;
  }

  /** save applies the settings; an invalid config stops the core, which the store then shows. */
  async function save(): Promise<void> {
    const sharing = sendHWID.value;
    const extra =
      sharing === initialHWID.value
        ? {}
        : { sendHWID: sharing, ...(!sharing ? { retainHWID } : {}) };
    const loading = openLoading();
    const control = new AbortController();
    try {
      await watchConnected(
        putSetting(
          { ...toRequest(form), ...extra },
          { signal: control.signal },
        ),
        () => control.abort(),
      );
      initialHWID.value = sharing;
      saved.value = JSON.stringify(form);
    } catch (err) {
      // the backend restores the previous setting and keeps the core as it
      // was; the touch says which state that is, and the form goes back to
      // what is stored so the rejected values are not resent by the next save
      await Promise.all([
        getTouch().then((res) =>
          store.setRunning(
            runningOf(res.running, !!res.networkPaused),
            !!res.networkPaused,
          ),
        ),
        load(),
      ]).catch(() => {});
      throw err;
    } finally {
      loading.close();
    }
  }

  return {
    form,
    ready,
    dirty,
    sendHWID,
    setHWID,
    localGFWListVersion,
    localGeositeVersion,
    remoteGFWListVersion,
    load,
    loadRemoteVersion,
    save,
  };
}
