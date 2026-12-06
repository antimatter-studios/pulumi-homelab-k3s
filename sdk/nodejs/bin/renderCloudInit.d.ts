import * as pulumi from "@pulumi/pulumi";
/**
 * Render cloud-config user data for a k3s server or agent on a systemd image. Use the Output form to retain the secrecy of the user data.
 */
export declare function renderCloudInit(args: RenderCloudInitArgs, opts?: pulumi.InvokeOptions): Promise<RenderCloudInitResult>;
export interface RenderCloudInitArgs {
    binary?: string;
    /**
     * SHA-256 checksums keyed by release artifact, as in K3sBinary.
     */
    checksums: {
        [key: string]: string;
    };
    clusterInit?: boolean;
    dataDir?: string;
    disable?: string[];
    enabled?: boolean;
    extra?: {
        [key: string]: any;
    };
    kubeletArg?: string[];
    nodeLabel?: string[];
    nodeName?: string;
    nodeTaint?: string[];
    prune?: boolean;
    requiresMount?: string;
    /**
     * The k3s role: server or agent. Use the corresponding resource inputs for that role.
     */
    role: string;
    server?: string;
    snapshotter?: string;
    started?: boolean;
    tlsSan?: string[];
    token?: string;
    /**
     * The pinned k3s release tag, as in K3sBinary.
     */
    version: string;
}
export interface RenderCloudInitResult {
    readonly userData: string;
}
/**
 * Render cloud-config user data for a k3s server or agent on a systemd image. Use the Output form to retain the secrecy of the user data.
 */
export declare function renderCloudInitOutput(args: RenderCloudInitOutputArgs, opts?: pulumi.InvokeOutputOptions): pulumi.Output<RenderCloudInitResult>;
export interface RenderCloudInitOutputArgs {
    binary?: pulumi.Input<string | undefined>;
    /**
     * SHA-256 checksums keyed by release artifact, as in K3sBinary.
     */
    checksums: pulumi.Input<{
        [key: string]: pulumi.Input<string>;
    }>;
    clusterInit?: pulumi.Input<boolean | undefined>;
    dataDir?: pulumi.Input<string | undefined>;
    disable?: pulumi.Input<pulumi.Input<string>[] | undefined>;
    enabled?: pulumi.Input<boolean | undefined>;
    extra?: pulumi.Input<{
        [key: string]: any;
    } | undefined>;
    kubeletArg?: pulumi.Input<pulumi.Input<string>[] | undefined>;
    nodeLabel?: pulumi.Input<pulumi.Input<string>[] | undefined>;
    nodeName?: pulumi.Input<string | undefined>;
    nodeTaint?: pulumi.Input<pulumi.Input<string>[] | undefined>;
    prune?: pulumi.Input<boolean | undefined>;
    requiresMount?: pulumi.Input<string | undefined>;
    /**
     * The k3s role: server or agent. Use the corresponding resource inputs for that role.
     */
    role: pulumi.Input<string>;
    server?: pulumi.Input<string | undefined>;
    snapshotter?: pulumi.Input<string | undefined>;
    started?: pulumi.Input<boolean | undefined>;
    tlsSan?: pulumi.Input<pulumi.Input<string>[] | undefined>;
    token?: pulumi.Input<string | undefined>;
    /**
     * The pinned k3s release tag, as in K3sBinary.
     */
    version: pulumi.Input<string>;
}
//# sourceMappingURL=renderCloudInit.d.ts.map