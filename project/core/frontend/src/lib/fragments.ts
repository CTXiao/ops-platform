import type { Component } from "vue";
import type { Asset, UIFragment } from "../types";

export interface FragmentAction {
  id: string;
  title?: string;
  capability: string;
  confirm?: boolean;
  destructive?: boolean;
}

export interface FragmentSection {
  id: string;
  title?: string;
  fields?: string[];
}

const componentModules = import.meta.glob("../../../../modules/**/frontend/*.vue") as Record<
  string,
  () => Promise<Component>
>;

export function cardFields(fragment: UIFragment): string[] {
  const card = fragment.slots["object.card"] as { fields?: unknown } | undefined;
  return stringList(card?.fields);
}

export function inspectorSections(fragment: UIFragment): FragmentSection[] {
  const raw = fragment.slots["object.inspector.sections"];
  if (!Array.isArray(raw)) {
    return [];
  }
  return raw
    .filter((item): item is Record<string, unknown> => typeof item === "object" && item !== null)
    .map((item) => ({
      id: String(item.id ?? ""),
      title: typeof item.title === "string" ? item.title : undefined,
      fields: stringList(item.fields)
    }))
    .filter((item) => item.id !== "");
}

export function actions(fragment: UIFragment): FragmentAction[] {
  const raw = fragment.slots["object.actions"];
  if (!Array.isArray(raw)) {
    return [];
  }
  return raw
    .filter((item): item is Record<string, unknown> => typeof item === "object" && item !== null)
    .map((item) => ({
      id: String(item.id ?? ""),
      title: typeof item.title === "string" ? item.title : undefined,
      capability: String(item.capability ?? ""),
      confirm: item.confirm === true,
      destructive: item.destructive === true
    }))
    .filter((item) => item.id !== "" && item.capability !== "");
}

export function fieldValue(asset: Asset, field: string): string {
  const record = asset as unknown as Record<string, unknown>;
  if (field in record) {
    const value = record[field];
    return value === undefined || value === null || value === "" ? "-" : String(value);
  }
  const labeled = asset.labels?.[field];
  return labeled === undefined || labeled === "" ? "-" : labeled;
}

export function customComponent(fragment: UIFragment): (() => Promise<Component>) | null {
  const component = fragment.components?.find((item) => item.slot === "object.card");
  if (!component) {
    return null;
  }
  const suffix = "/frontend/" + component.file.replace(/^\.\//, "");
  const key = Object.keys(componentModules).find((item) => item.endsWith(suffix));
  return key ? componentModules[key] : null;
}

function stringList(value: unknown): string[] {
  if (!Array.isArray(value)) {
    return [];
  }
  return value.filter((item): item is string => typeof item === "string" && item !== "");
}
