import "./index.css";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./app/App";
import { ConnectionsProvider } from "./app/connections";
import { NavigationProvider } from "./app/navigation";
import { BubbleProvider } from "./components/bubble";
import { TooltipProvider } from "./components/ui/tooltip";
import { DockProvider } from "./features/dock/useDock";

const client = new QueryClient({ defaultOptions: { queries: { retry: 1, staleTime: 2_000 } } });

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={client}>
      <ConnectionsProvider>
        <NavigationProvider>
          <TooltipProvider delayDuration={300}>
            <DockProvider>
              <BubbleProvider>
                <App />
              </BubbleProvider>
            </DockProvider>
          </TooltipProvider>
        </NavigationProvider>
      </ConnectionsProvider>
    </QueryClientProvider>
  </StrictMode>,
);
