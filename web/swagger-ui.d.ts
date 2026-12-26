declare module "swagger-ui-dist/swagger-ui-bundle.js" {
  export default function SwaggerUI(options: {
    domNode: HTMLElement;
    url: string;
    validatorUrl: null;
    persistAuthorization: boolean;
    docExpansion: "list";
    filter: boolean;
    displayRequestDuration: boolean;
    requestInterceptor: (request: {
      url: string;
      headers: Record<string, string>;
    }) => Promise<typeof request>;
    onComplete: () => void;
  }): {
    preauthorizeApiKey: (scheme: string, value: string) => void;
  };
}
