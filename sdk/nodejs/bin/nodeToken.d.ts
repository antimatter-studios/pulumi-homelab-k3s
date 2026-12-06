import * as pulumi from "@pulumi/pulumi";
/**
 * The join token read from a k3s server.
 */
export declare class NodeToken extends pulumi.CustomResource {
    /**
     * Get an existing NodeToken resource's state with the given name, ID, and optional extra
     * properties used to qualify the lookup.
     *
     * @param name The _unique_ name of the resulting resource.
     * @param id The _unique_ provider ID of the resource to lookup.
     * @param opts Optional settings to control the behavior of the CustomResource.
     */
    static get(name: string, id: pulumi.Input<pulumi.ID>, opts?: pulumi.CustomResourceOptions): NodeToken;
    /**
     * Check whether an existing NodeToken resource with the given ID exists.
     *
     * @param id The _unique_ provider ID of the resource to check.
     * @param opts Optional settings to control the behavior of the CustomResource.
     */
    static exists(id: pulumi.Input<string>, opts?: pulumi.CustomResourceOptions): pulumi.Output<boolean>;
    /**
     * Returns true if the given object is an instance of NodeToken.  This is designed to work even
     * when multiple copies of the Pulumi SDK have been loaded into the same process.
     */
    static isInstance(obj: any): obj is NodeToken;
    readonly dataDir: pulumi.Output<string | undefined>;
    readonly readySeconds: pulumi.Output<number | undefined>;
    readonly token: pulumi.Output<string>;
    /**
     * Create a NodeToken resource with the given unique name, arguments, and options.
     *
     * @param name The _unique_ name of the resource.
     * @param args The arguments to use to populate this resource's properties.
     * @param opts A bag of options that control this resource's behavior.
     */
    constructor(name: string, args?: NodeTokenArgs, opts?: pulumi.CustomResourceOptions);
}
/**
 * The set of arguments for constructing a NodeToken resource.
 */
export interface NodeTokenArgs {
    dataDir?: pulumi.Input<string | undefined>;
    readySeconds?: pulumi.Input<number | undefined>;
}
//# sourceMappingURL=nodeToken.d.ts.map