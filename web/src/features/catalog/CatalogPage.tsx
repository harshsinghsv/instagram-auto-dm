import { useState, type FormEvent } from "react";
import { ExternalLink, FileText, Package, Pencil, Plus, Star, Trash2 } from "lucide-react";
import type { DMTemplate, DMTemplateInput, Product, ProductInput } from "@/lib/types";
import { cn } from "@/lib/cn";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Input, Textarea } from "@/components/ui/Input";
import { Modal } from "@/components/ui/Modal";
import { StatusBadge } from "@/components/shared/StatusBadge";

interface CatalogPageProps {
  products: Product[];
  templates: DMTemplate[];
  onSaveProduct: (input: ProductInput, editingId?: number) => Promise<void>;
  onDeleteProduct: (id: number) => Promise<void>;
  onSaveTemplate: (input: DMTemplateInput, editingId?: number) => Promise<void>;
  onDeleteTemplate: (id: number) => Promise<void>;
}

const EMPTY_PRODUCT: ProductInput = {
  name: "",
  description: "",
  price: 0,
  image_url: "",
  product_link: "",
};

const EMPTY_TEMPLATE: DMTemplateInput = {
  template_name: "",
  message_text: "Hey @{{username}} — here is what you requested: {{link}}",
  include_download_link: true,
  download_link: "",
  include_product_info: false,
  is_default: false,
};

export function CatalogPage({
  products,
  templates,
  onSaveProduct,
  onDeleteProduct,
  onSaveTemplate,
  onDeleteTemplate,
}: CatalogPageProps) {
  const [tab, setTab] = useState<"products" | "templates">("products");
  const [productModalOpen, setProductModalOpen] = useState(false);
  const [editingProductId, setEditingProductId] = useState<number | undefined>();
  const [productForm, setProductForm] = useState<ProductInput>(EMPTY_PRODUCT);

  const [templateModalOpen, setTemplateModalOpen] = useState(false);
  const [editingTemplateId, setEditingTemplateId] = useState<number | undefined>();
  const [templateForm, setTemplateForm] = useState<DMTemplateInput>(EMPTY_TEMPLATE);

  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  const openNewProduct = () => {
    setError("");
    setEditingProductId(undefined);
    setProductForm(EMPTY_PRODUCT);
    setProductModalOpen(true);
  };

  const openEditProduct = (p: Product) => {
    setError("");
    setEditingProductId(p.id);
    setProductForm({
      name: p.name,
      description: p.description,
      price: p.price,
      image_url: p.image_url,
      product_link: p.product_link,
    });
    setProductModalOpen(true);
  };

  const openNewTemplate = () => {
    setError("");
    setEditingTemplateId(undefined);
    setTemplateForm(EMPTY_TEMPLATE);
    setTemplateModalOpen(true);
  };

  const openEditTemplate = (t: DMTemplate) => {
    setError("");
    setEditingTemplateId(t.id);
    setTemplateForm({
      product_id: t.product_id,
      template_name: t.template_name,
      message_text: t.message_text,
      include_download_link: t.include_download_link,
      download_link: t.download_link,
      include_product_info: t.include_product_info,
      is_default: t.is_default,
    });
    setTemplateModalOpen(true);
  };

  const submitProduct = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    setSaving(true);
    try {
      await onSaveProduct(productForm, editingProductId);
      setProductModalOpen(false);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to save product");
    } finally {
      setSaving(false);
    }
  };

  const submitTemplate = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    setSaving(true);
    try {
      await onSaveTemplate(templateForm, editingTemplateId);
      setTemplateModalOpen(false);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to save template");
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-end sm:justify-between gap-4">
        <div>
          <p className="font-mono text-[11px] uppercase tracking-[0.12em] text-muted-foreground">
            Automations
          </p>
          <h1 className="text-2xl font-semibold tracking-tight mt-1">Products &amp; templates</h1>
          <p className="text-sm text-muted-foreground mt-0.5">
            Manage reusable destination products and DM message templates for your linked account.
          </p>
        </div>

        <Button
          variant="primary"
          onClick={tab === "products" ? openNewProduct : openNewTemplate}
        >
          <Plus className="size-4" />
          {tab === "products" ? "New product" : "New template"}
        </Button>
      </div>

      {/* Segmented tabs */}
      <div className="inline-flex rounded-[10px] border border-border bg-muted/40 p-1 gap-1">
        <button
          type="button"
          onClick={() => setTab("products")}
          className={cn(
            "inline-flex items-center gap-1.5 rounded-[7px] px-3 py-1.5 text-xs font-medium transition-colors cursor-pointer",
            tab === "products"
              ? "bg-background text-foreground shadow-sm ring-1 ring-border"
              : "text-muted-foreground hover:text-foreground",
          )}
        >
          <Package className="size-3.5" />
          Products ({products.length})
        </button>
        <button
          type="button"
          onClick={() => setTab("templates")}
          className={cn(
            "inline-flex items-center gap-1.5 rounded-[7px] px-3 py-1.5 text-xs font-medium transition-colors cursor-pointer",
            tab === "templates"
              ? "bg-background text-foreground shadow-sm ring-1 ring-border"
              : "text-muted-foreground hover:text-foreground",
          )}
        >
          <FileText className="size-3.5" />
          DM Templates ({templates.length})
        </button>
      </div>

      {tab === "products" && (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          {products.map((p) => (
            <Card key={p.id} className="p-5 flex flex-col gap-3">
              <div className="flex items-start justify-between gap-3">
                <div className="min-w-0">
                  <h3 className="text-sm font-semibold truncate">{p.name}</h3>
                  <p className="text-xs text-muted-foreground mt-0.5 line-clamp-2">
                    {p.description || "No description"}
                  </p>
                </div>
                <StatusBadge
                  label={p.price > 0 ? `$${p.price.toFixed(2)}` : "Free"}
                  tone={p.price > 0 ? "success" : "neutral"}
                />
              </div>

              <div className="mt-auto pt-3 border-t border-border flex items-center justify-between gap-2">
                {p.product_link ? (
                  <a
                    href={p.product_link}
                    target="_blank"
                    rel="noreferrer"
                    className="inline-flex items-center gap-1 text-xs font-mono text-muted-foreground hover:text-foreground truncate"
                  >
                    <ExternalLink className="size-3 shrink-0" />
                    <span className="truncate">{p.product_link.replace(/^https?:\/\//, "")}</span>
                  </a>
                ) : (
                  <span className="text-xs text-muted-foreground">No URL</span>
                )}
                <div className="flex items-center gap-1 shrink-0">
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => openEditProduct(p)}
                    aria-label="Edit product"
                  >
                    <Pencil className="size-3.5" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => void onDeleteProduct(p.id)}
                    aria-label="Delete product"
                  >
                    <Trash2 className="size-3.5 text-danger" />
                  </Button>
                </div>
              </div>
            </Card>
          ))}
          {products.length === 0 && (
            <Card className="p-8 text-center md:col-span-2">
              <p className="text-sm text-muted-foreground">No products yet. Add your first link or lead magnet.</p>
            </Card>
          )}
        </div>
      )}

      {tab === "templates" && (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          {templates.map((t) => {
            const linkedProduct = products.find((p) => p.id === t.product_id);
            return (
              <Card key={t.id} className="p-5 flex flex-col gap-3">
                <div className="flex items-start justify-between gap-3">
                  <div className="min-w-0">
                    <div className="flex items-center gap-2">
                      <h3 className="text-sm font-semibold truncate">
                        {t.template_name || "Untitled template"}
                      </h3>
                      {t.is_default && (
                        <span className="inline-flex items-center gap-1 rounded-full border border-warning/30 bg-warning/10 px-1.5 py-0.5 font-mono text-[10px] font-medium text-warning">
                          <Star className="size-2.5" />
                          Default
                        </span>
                      )}
                    </div>
                    {linkedProduct && (
                      <p className="text-[11px] font-mono text-muted-foreground mt-0.5">
                        Product: {linkedProduct.name}
                      </p>
                    )}
                  </div>
                  <div className="flex items-center gap-1 shrink-0">
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => openEditTemplate(t)}
                      aria-label="Edit template"
                    >
                      <Pencil className="size-3.5" />
                    </Button>
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => void onDeleteTemplate(t.id)}
                      aria-label="Delete template"
                    >
                      <Trash2 className="size-3.5 text-danger" />
                    </Button>
                  </div>
                </div>

                <p className="rounded-[8px] border border-border bg-muted/40 px-3 py-2 text-xs leading-relaxed text-foreground/90">
                  {t.message_text}
                </p>

                {t.download_link && (
                  <p className="text-[11px] font-mono text-muted-foreground truncate">
                    Link: {t.download_link}
                  </p>
                )}
              </Card>
            );
          })}
          {templates.length === 0 && (
            <Card className="p-8 text-center md:col-span-2">
              <p className="text-sm text-muted-foreground">No DM templates yet. Create one to reuse across rules.</p>
            </Card>
          )}
        </div>
      )}

      {/* Product Modal */}
      <Modal
        open={productModalOpen}
        onClose={() => setProductModalOpen(false)}
        title={editingProductId ? "Edit product" : "New product"}
      >
        <form onSubmit={submitProduct} className="space-y-3.5">
          <div className="space-y-1">
            <label className="text-xs font-medium text-muted-foreground">Name</label>
            <Input
              required
              placeholder="SwiftDL Desktop App"
              value={productForm.name}
              onChange={(e) => setProductForm({ ...productForm, name: e.target.value })}
            />
          </div>
          <div className="space-y-1">
            <label className="text-xs font-medium text-muted-foreground">Description</label>
            <Textarea
              rows={2}
              placeholder="Short summary included when product info is toggled."
              value={productForm.description}
              onChange={(e) => setProductForm({ ...productForm, description: e.target.value })}
            />
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div className="space-y-1">
              <label className="text-xs font-medium text-muted-foreground">Price (USD)</label>
              <Input
                type="number"
                min={0}
                step="0.01"
                value={productForm.price}
                onChange={(e) =>
                  setProductForm({ ...productForm, price: Number(e.target.value) || 0 })
                }
              />
            </div>
            <div className="space-y-1">
              <label className="text-xs font-medium text-muted-foreground">Destination URL</label>
              <Input
                type="url"
                placeholder="https://swiftdl.harshhh.me"
                value={productForm.product_link}
                onChange={(e) => setProductForm({ ...productForm, product_link: e.target.value })}
              />
            </div>
          </div>

          {error && (
            <p className="rounded-[8px] border border-danger/30 bg-danger/10 px-3 py-2 text-xs text-danger">
              {error}
            </p>
          )}

          <div className="flex justify-end gap-2 pt-2">
            <Button type="button" variant="outline" onClick={() => setProductModalOpen(false)}>
              Cancel
            </Button>
            <Button type="submit" variant="primary" disabled={saving}>
              {saving ? "Saving…" : "Save product"}
            </Button>
          </div>
        </form>
      </Modal>

      {/* Template Modal */}
      <Modal
        open={templateModalOpen}
        onClose={() => setTemplateModalOpen(false)}
        title={editingTemplateId ? "Edit DM template" : "New DM template"}
      >
        <form onSubmit={submitTemplate} className="space-y-3.5">
          <div className="space-y-1">
            <label className="text-xs font-medium text-muted-foreground">Template name</label>
            <Input
              required
              placeholder="SwiftDL Release Drop"
              value={templateForm.template_name}
              onChange={(e) => setTemplateForm({ ...templateForm, template_name: e.target.value })}
            />
          </div>
          <div className="space-y-1">
            <label className="text-xs font-medium text-muted-foreground">Message text</label>
            <Textarea
              required
              rows={3}
              value={templateForm.message_text}
              onChange={(e) => setTemplateForm({ ...templateForm, message_text: e.target.value })}
            />
            <p className="text-[11px] font-mono text-muted-foreground">
              Variables: {"{{username}}"}, {"{{link}}"}, {"{{comment}}"}
            </p>
          </div>
          <div className="space-y-1">
            <label className="text-xs font-medium text-muted-foreground">Download / CTA link</label>
            <Input
              type="url"
              placeholder="https://swiftdl.harshhh.me"
              value={templateForm.download_link}
              onChange={(e) => setTemplateForm({ ...templateForm, download_link: e.target.value })}
            />
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 items-center">
            <div className="space-y-1">
              <label className="text-xs font-medium text-muted-foreground">Linked product</label>
              <select
                value={templateForm.product_id ?? ""}
                onChange={(e) =>
                  setTemplateForm({
                    ...templateForm,
                    product_id: e.target.value ? Number(e.target.value) : undefined,
                  })
                }
                className="flex h-9 w-full rounded-[8px] border border-border bg-background px-3 text-sm focus:outline-none focus:ring-2 focus:ring-ring/40"
              >
                <option value="">None</option>
                {products.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.name}
                  </option>
                ))}
              </select>
            </div>
            <label className="flex items-center gap-2 text-xs text-muted-foreground pt-4 cursor-pointer">
              <input
                type="checkbox"
                checked={templateForm.is_default}
                onChange={(e) => setTemplateForm({ ...templateForm, is_default: e.target.checked })}
                className="rounded border-border"
              />
              Set as default template
            </label>
          </div>

          {error && (
            <p className="rounded-[8px] border border-danger/30 bg-danger/10 px-3 py-2 text-xs text-danger">
              {error}
            </p>
          )}

          <div className="flex justify-end gap-2 pt-2">
            <Button type="button" variant="outline" onClick={() => setTemplateModalOpen(false)}>
              Cancel
            </Button>
            <Button type="submit" variant="primary" disabled={saving}>
              {saving ? "Saving…" : "Save template"}
            </Button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
