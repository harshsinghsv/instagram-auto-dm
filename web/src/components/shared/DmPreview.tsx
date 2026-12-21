import { CheckCheck } from "lucide-react";
import { initials } from "@/lib/format";

interface DmPreviewProps {
  accountUsername: string;
  commenterUsername: string;
  commentText: string;
  dmText: string;
  publicReplyText?: string;
}

export function DmPreview({
  accountUsername,
  commenterUsername,
  commentText,
  dmText,
  publicReplyText,
}: DmPreviewProps) {
  const handle = accountUsername.replace(/^@/, "") || "harshsinghsv";
  const commenter = commenterUsername.replace(/^@/, "") || "alex";

  return (
    <div className="rounded-[14px] border border-border bg-background overflow-hidden">
      <div className="flex items-center gap-2.5 px-3.5 py-2.5 border-b border-border bg-muted/30">
        <div className="flex size-7 items-center justify-center rounded-full bg-muted text-[11px] font-semibold text-foreground">
          {initials(commenter)}
        </div>
        <div className="min-w-0 flex-1">
          <p className="text-xs font-semibold text-foreground truncate">@{commenter}</p>
          <p className="text-[10px] font-mono text-muted-foreground">Private Reply Preview</p>
        </div>
        <span className="size-2 rounded-full bg-success" />
      </div>

      <div className="p-3.5 space-y-3 min-h-[170px] flex flex-col justify-end">
        <div className="rounded-[10px] border border-border/80 bg-muted/30 px-3 py-2">
          <p className="text-[10px] font-mono uppercase tracking-[0.08em] text-muted-foreground">
            Comment on post
          </p>
          <p className="text-xs text-foreground mt-0.5">
            <span className="font-semibold">@{commenter}</span>{" "}
            {commentText || "Can you send me the link?"}
          </p>
          {publicReplyText && (
            <p className="text-[11px] text-muted-foreground mt-1.5 pl-2.5 border-l border-border">
              <span className="font-medium text-foreground">@{handle}</span> {publicReplyText}
            </p>
          )}
        </div>

        <div className="flex justify-end">
          <div className="max-w-[88%] rounded-[14px] rounded-br-[4px] bg-primary text-primary-foreground px-3.5 py-2 text-xs leading-relaxed">
            {dmText || "Write your DM message template to preview it here."}
          </div>
        </div>

        <div className="flex items-center justify-end gap-1 text-[10px] text-muted-foreground font-mono">
          <span>Sent via Private Replies v22.0</span>
          <CheckCheck className="size-3" />
        </div>
      </div>
    </div>
  );
}
