import * as pulumi from "@pulumi/pulumi";
/**
 * A k3s control-plane node and its systemd unit.
 */
export declare class K3sServer extends pulumi.CustomResource {
    /**
     * Get an existing K3sServer resource's state with the given name, ID, and optional extra
     * properties used to qualify the lookup.
     *
     * @param name The _unique_ name of the resulting resource.
     * @param id The _unique_ provider ID of the resource to lookup.
     * @param opts Optional settings to control the behavior of the CustomResource.
     */
    static get(name: string, id: pulumi.Input<pulumi.ID>, opts?: pulumi.CustomResourceOptions): K3sServer;
    /**
     * Check whether an existing K3sServer resource with the given ID exists.
     *
     * @param id The _unique_ provider ID of the resource to check.
     * @param opts Optional settings to control the behavior of the CustomResource.
     */
    static exists(id: pulumi.Input<string>, opts?: pulumi.CustomResourceOptions): pulumi.Output<boolean>;
    /**
     * Returns true if the given object is an instance of K3sServer.  This is designed to work even
     * when multiple copies of the Pulumi SDK have been loaded into the same process.
     */
    static isInstance(obj: any): obj is K3sServer;
    readonly config: pulumi.Output<string>;
    readonly configMode: pulumi.Output<string>;
    readonly enabled: pulumi.Output<boolean>;
    readonly prune: pulumi.Output<boolean | undefined>;
    readonly started: pulumi.Output<boolean>;
    readonly unit: pulumi.Output<string>;
    readonly unitMode: pulumi.Output<string>;
    readonly written: pulumi.Output<boolean | undefined>;
    /**
     * Create a K3sServer resource with the given unique name, arguments, and options.
     *
     * @param name The _unique_ name of the resource.
     * @param args The arguments to use to populate this resource's properties.
     * @param opts A bag of options that control this resource's behavior.
     */
    constructor(name: string, args?: K3sServerArgs, opts?: pulumi.CustomResourceOptions);
}
/**
 * The set of arguments for constructing a K3sServer resource.
 */
export interface K3sServerArgs {
    binary?: pulumi.Input<string | undefined>;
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
    server?: pulumi.Input<string | undefined>;
    snapshotter?: pulumi.Input<string | undefined>;
    started?: pulumi.Input<boolean | undefined>;
    tlsSan?: pulumi.Input<pulumi.Input<string>[] | undefined>;
    token?: pulumi.Input<string | undefined>;
}
//# sourceMappingURL=k3sServer.d.ts.map