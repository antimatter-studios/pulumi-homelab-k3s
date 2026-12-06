import * as pulumi from "@pulumi/pulumi";
/**
 * Rename a local file to the next available .N.old path when the resource is created.
 */
export declare class LocalFileRotate extends pulumi.CustomResource {
    /**
     * Get an existing LocalFileRotate resource's state with the given name, ID, and optional extra
     * properties used to qualify the lookup.
     *
     * @param name The _unique_ name of the resulting resource.
     * @param id The _unique_ provider ID of the resource to lookup.
     * @param opts Optional settings to control the behavior of the CustomResource.
     */
    static get(name: string, id: pulumi.Input<pulumi.ID>, opts?: pulumi.CustomResourceOptions): LocalFileRotate;
    /**
     * Check whether an existing LocalFileRotate resource with the given ID exists.
     *
     * @param id The _unique_ provider ID of the resource to check.
     * @param opts Optional settings to control the behavior of the CustomResource.
     */
    static exists(id: pulumi.Input<string>, opts?: pulumi.CustomResourceOptions): pulumi.Output<boolean>;
    /**
     * Returns true if the given object is an instance of LocalFileRotate.  This is designed to work even
     * when multiple copies of the Pulumi SDK have been loaded into the same process.
     */
    static isInstance(obj: any): obj is LocalFileRotate;
    readonly path: pulumi.Output<string>;
    readonly rotatedAt: pulumi.Output<string | undefined>;
    readonly rotatedTo: pulumi.Output<string | undefined>;
    /**
     * Create a LocalFileRotate resource with the given unique name, arguments, and options.
     *
     * @param name The _unique_ name of the resource.
     * @param args The arguments to use to populate this resource's properties.
     * @param opts A bag of options that control this resource's behavior.
     */
    constructor(name: string, args: LocalFileRotateArgs, opts?: pulumi.CustomResourceOptions);
}
/**
 * The set of arguments for constructing a LocalFileRotate resource.
 */
export interface LocalFileRotateArgs {
    path: pulumi.Input<string>;
}
//# sourceMappingURL=localFileRotate.d.ts.map